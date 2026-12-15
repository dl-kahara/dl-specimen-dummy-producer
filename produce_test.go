package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func init() {
	slog.SetDefault(slog.New(slog.DiscardHandler))
}

// newConsumer starts a server that behaves like the dummy consumer, and counts
// the connections it accepts.
func newConsumer(t testing.TB, handler http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	if handler == nil {
		handler = func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if ct := r.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
			}
			checksum := sha256.Sum256(body)
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusCreated)
			if _, err := w.Write(checksum[:]); err != nil {
				t.Errorf("write response: %v", err)
			}
		}
	}
	server := httptest.NewUnstartedServer(handler)
	var conns atomic.Int32
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	return server, &conns
}

func newProducer(url string, primeBits int) *Producer {
	return NewProducer(&Config{
		PrimeBits:      primeBits,
		Consumer:       url,
		Workers:        1,
		RequestTimeout: DefaultRequestTimeout,
	})
}

func TestProduceOne(t *testing.T) {
	server, conns := newConsumer(t, nil)
	producer := newProducer(server.URL, 256)

	var buf []byte
	for range 10 {
		var err error
		if buf, err = producer.ProduceOne(context.Background(), buf[:0]); err != nil {
			t.Fatal(err)
		}
	}
	if n := conns.Load(); n != 1 {
		t.Errorf("opened %d connections for 10 requests, want 1", n)
	}
}

func TestPostRejectsBadResponses(t *testing.T) {
	tests := []struct {
		name string
		body func(payload []byte) []byte
	}{
		{"wrong checksum", func(payload []byte) []byte { c := sha256.Sum256(append(payload, ' ')); return c[:] }},
		{"empty body", func([]byte) []byte { return nil }},
		{"truncated checksum", func(payload []byte) []byte { c := sha256.Sum256(payload); return c[:31] }},
		{"checksum with trailing bytes", func(payload []byte) []byte { c := sha256.Sum256(payload); return append(c[:], '\n') }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := newConsumer(t, func(w http.ResponseWriter, r *http.Request) {
				payload, _ := io.ReadAll(r.Body)
				if _, err := w.Write(tt.body(payload)); err != nil {
					t.Errorf("write response: %v", err)
				}
			})
			if err := newProducer(server.URL, 64).Post(context.Background(), []byte(`{}`)); err == nil {
				t.Fatal("Post succeeded, want an error")
			}
		})
	}
}

func TestPostTimesOut(t *testing.T) {
	release := make(chan struct{})
	server, _ := newConsumer(t, func(w http.ResponseWriter, r *http.Request) {
		<-release
	})
	t.Cleanup(func() { close(release) }) // runs before server.Close
	producer := NewProducer(&Config{Consumer: server.URL, Workers: 1, RequestTimeout: 50 * time.Millisecond})
	if err := producer.Post(context.Background(), []byte(`{}`)); err == nil {
		t.Fatal("Post succeeded, want a timeout")
	}
}

func TestRunStopsWithContext(t *testing.T) {
	server, _ := newConsumer(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	newProducer(server.URL, 64).Run(ctx) // must return instead of exiting the program
}

func TestAppendPayload(t *testing.T) {
	const primeBits = 512
	prefix := []byte("prefix")
	out, err := AppendPayload(prefix, primeBits)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(out), "prefix") {
		t.Fatalf("AppendPayload overwrote dst: %q", out)
	}
	raw := out[len(prefix):]

	var payload Payload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("invalid JSON %q: %v", raw, err)
	}
	if want, _ := json.Marshal(payload); string(raw) != string(want) {
		t.Errorf("payload = %s, want json.Marshal output %s", raw, want)
	}
	if _, err := time.Parse(time.RFC3339Nano, payload.Timestamp); err != nil {
		t.Errorf("timestamp: %v", err)
	}
	prime, ok := new(big.Int).SetString(payload.Prime, 16)
	if !ok {
		t.Fatalf("prime %q is not hex", payload.Prime)
	}
	if prime.BitLen() != primeBits || !prime.ProbablyPrime(20) {
		t.Errorf("prime has %d bits, probably prime %v; want %d bits, a prime", prime.BitLen(), prime.ProbablyPrime(20), primeBits)
	}
}

func TestConfig(t *testing.T) {
	t.Setenv("PRIMEBITS", "2048")
	t.Setenv("WORKERS", "4")
	t.Setenv("REQUEST_TIMEOUT", "3s")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("ENABLE_PPROF", "true")
	c := NewConfig()
	if c.PrimeBits != 2048 || c.Workers != 4 || c.RequestTimeout != 3*time.Second || c.LogLevel != slog.LevelDebug || !c.EnablePprof {
		t.Errorf("config = %+v", c)
	}

	t.Setenv("PRIMEBITS", "0")
	t.Setenv("WORKERS", "zero")
	t.Setenv("REQUEST_TIMEOUT", "-1s")
	t.Setenv("LOG_LEVEL", "loud")
	t.Setenv("ENABLE_PPROF", "")
	c = NewConfig()
	if c.PrimeBits != DefaultPrimeBits || c.Workers != DefaultWorkers || c.RequestTimeout != DefaultRequestTimeout || c.LogLevel != DefaultLogLevel || c.EnablePprof {
		t.Errorf("invalid values not replaced by defaults: %+v", c)
	}
}

func TestMetricsMux(t *testing.T) {
	get := func(h http.Handler, path string) int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Code
	}

	metrics := MetricsMux(false)
	for path, want := range map[string]int{"/metrics": 200, "/healthz": 200, "/": 404, "/debug/pprof/": 404} {
		if code := get(metrics, path); code != want {
			t.Errorf("GET %s = %d, want %d", path, code, want)
		}
	}
	if code := get(MetricsMux(true), "/debug/pprof/"); code != http.StatusOK {
		t.Errorf("GET /debug/pprof/ with pprof enabled = %d, want %d", code, http.StatusOK)
	}
}

// BenchmarkProduce measures one generate-and-POST round trip. Prime generation
// dominates at realistic sizes (about 0.5 s at 2048 bits, 8 s at 4096 on an
// Apple M3), so 64-bit primes are used to expose the producer's own overhead.
func BenchmarkProduce(b *testing.B) {
	server, _ := newConsumer(b, nil)
	producer := newProducer(server.URL, 64)
	var buf []byte
	b.ReportAllocs()
	for b.Loop() {
		var err error
		if buf, err = producer.ProduceOne(context.Background(), buf[:0]); err != nil {
			b.Fatal(err)
		}
	}
}
