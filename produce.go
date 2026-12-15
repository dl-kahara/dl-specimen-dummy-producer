package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

// At most this much of an unexpected response body is read, so that a
// misbehaving consumer cannot make the producer buffer it all.
const maxDrainBytes = 64 << 10 // 64 KiB

// Producer POSTs payloads to a consumer and verifies their checksums.
type Producer struct {
	client    *http.Client
	consumer  string
	primeBits int
}

func NewProducer(config *Config) *Producer {
	// Keep one idle connection per worker, instead of the default two, so
	// that every worker can reuse its connection to the consumer.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = config.Workers

	return &Producer{
		client: &http.Client{
			Transport: transport,
			Timeout:   config.RequestTimeout,
		},
		consumer:  config.Consumer,
		primeBits: config.PrimeBits,
	}
}

// Run generates and POSTs payloads until ctx is done, and stops the program
// on the first failure.
func (p *Producer) Run(ctx context.Context) {
	var payload []byte
	for ctx.Err() == nil {
		var err error
		if payload, err = p.ProduceOne(ctx, payload[:0]); err != nil {
			if ctx.Err() != nil {
				return
			}
			fatal("Failed to produce, giving up", "error", err)
		}
	}
}

// ProduceOne generates a payload into buf, POSTs it and verifies the response.
// It returns buf, possibly grown, for reuse.
func (p *Producer) ProduceOne(ctx context.Context, buf []byte) ([]byte, error) {
	payload, err := AppendPayload(buf, p.primeBits)
	if err != nil {
		return payload, fmt.Errorf("generate payload: %w", err)
	}
	return payload, p.Post(ctx, payload)
}

// Post sends payload to the consumer and checks that the response body is its
// raw SHA256 checksum.
func (p *Producer) Post(ctx context.Context, payload []byte) error {
	// Checked up front, so that the attributes are not built when unused.
	debug := slog.Default().Enabled(ctx, slog.LevelDebug)
	if debug {
		slog.DebugContext(ctx, "POSTing payload", "payload", json.RawMessage(payload))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.consumer, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	response, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("POST payload: %w", err)
	}
	defer response.Body.Close()

	// One byte more than a checksum, to tell an exact match from a longer body.
	var got [sha256.Size + 1]byte
	n, err := io.ReadFull(response.Body, got[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("read response body: %w", err)
	}
	// Drain what is left, so that the connection can be reused. A failure
	// here only means the connection is not reused, so it is ignored.
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxDrainBytes))

	requestsProduced.Inc()
	bytesProduced.Add(float64(len(payload)))

	checksum := sha256.Sum256(payload)
	if !bytes.Equal(got[:n], checksum[:]) {
		return fmt.Errorf("unexpected response %q (Content-Type %q): expected %x, got %x",
			response.Status, response.Header.Get("Content-Type"), checksum, got[:n])
	}

	if debug {
		slog.DebugContext(ctx, "Got a valid response from server", "status", response.Status, "checksum", hex.EncodeToString(checksum[:]))
	}
	return nil
}
