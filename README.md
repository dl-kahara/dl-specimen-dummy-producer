# A dummy producer

This program generates an endless sequence of POST requests towards an HTTP endpoint
configured with `CONSUMER`.
The requests' JSON payloads contain an RFC3339-formatted timestamp and a random number
with a length of `PRIMEBITS` number of bits, that is
[likely to be a prime](https://pkg.go.dev/crypto/rand#Prime):

```json
{
  "timestamp": "2024-11-12T08:55:54.586005Z",
  "prime":"fecf8a4ca29a6839c4f8297260347a78aec61e2b8..."
}
```

The HTTP endpoint is expected to respond with a SHA256 of the received JSON payload,
in "raw" binary form (Base64-encoded here for convenience):

```
PHTZ7JEXHlJKCRz33UXzz+nslt77jK5o3VDbtxIaq6s=
```

All exceptional situations lead to program termination. This includes not being able to
connect to, or not receiving the correct SHA256 back from the endpoint within `REQUEST_TIMEOUT`.

Generating the prime takes almost all of the time: about 0.5 s of CPU at 2048 bits and 8 s
at 4096 bits (Apple M3). `WORKERS` sets how many request loops run concurrently; each can
keep one CPU core busy.

Following Prometheus-formatted counters (in addition to Golang's builtin metrics) are
exposed on `METRICS_ADDRESS` at `/metrics`, next to a `/healthz` endpoint for liveness and
readiness probes:

```
datalounges_producer_requests_total
datalounges_producer_bytes_total
```

## Runtime configuration

```console
# Configuration takes place over environment variables, and the defaults are as follows:
PRIMEBITS=4096 \
    CONSUMER=http://localhost:8080 \
    METRICS_ADDRESS=:9108 \
    WORKERS=1 \
    REQUEST_TIMEOUT=1s \
    LOG_LEVEL=info \
    ENABLE_PPROF=false \
    go run .
```

Logs are JSON lines on standard error, written with [log/slog](https://pkg.go.dev/log/slog).
`LOG_LEVEL` is one of `debug`, `info`, `warn` or `error`; `debug` logs every payload sent. `ENABLE_PPROF=true` exposes
[pprof](https://pkg.go.dev/net/http/pprof) at `/debug/pprof/` on `METRICS_ADDRESS`.

## Benchmarking

```console
go test -run '^$' -bench . -benchmem .
```

## Security scanning

CI scans the code with [gosec](https://github.com/securego/gosec); to run the same scan locally:

```console
go run github.com/securego/gosec/v2/cmd/gosec@v2.30.0 -tests ./...
```
