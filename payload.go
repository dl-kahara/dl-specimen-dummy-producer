package main

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// Payload documents the JSON that AppendPayload writes.
type Payload struct {
	Timestamp string `json:"timestamp"`
	Prime     string `json:"prime"`
}

// AppendPayload appends a JSON payload with the current time and a random
// prime of primeBits bits to dst, and returns the extended slice. The output
// is identical to json.Marshal of a Payload, without the reflection: neither
// an RFC 3339 timestamp nor hex digits ever need escaping.
func AppendPayload(dst []byte, primeBits int) ([]byte, error) {
	prime, err := rand.Prime(rand.Reader, primeBits)
	if err != nil {
		return dst, err
	}

	dst = append(dst, `{"timestamp":"`...)
	dst = time.Now().UTC().AppendFormat(dst, time.RFC3339Nano)
	dst = append(dst, `","prime":"`...)
	dst = hex.AppendEncode(dst, prime.Bytes())
	dst = append(dst, `"}`...)
	return dst, nil
}
