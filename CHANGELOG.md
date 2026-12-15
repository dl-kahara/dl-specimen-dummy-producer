# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project has no tagged
releases yet; the Helm chart is versioned separately in `chart/dummy-producer/Chart.yaml`.

## Unreleased

Throughput now scales with `WORKERS`. Generating the random prime takes almost all of each request's time (about
0.5 s at 2048 bits and 8 s at 4096 bits on an Apple M3), and the producer used to generate one at a time. Against
the dummy consumer at 2048 bits, 8 workers sent 4.7× as many requests as 1 worker (208 against 44 in 20 s). The
request path itself is unchanged at about 130 µs, mostly loopback HTTP, and allocates about 7% less
(`BenchmarkProduce` with 64-bit primes, both on Go 1.27.5: 296 → 274 allocations).

### Added

- `WORKERS` environment variable (default 1): the number of concurrent request loops.
- `REQUEST_TIMEOUT` environment variable (default `1s`, as before).
- `LOG_LEVEL` environment variable (default `info`): `debug`, `info`, `warn` or `error`.
- `ENABLE_PPROF` environment variable, exposing `/debug/pprof/` on `METRICS_ADDRESS`.
- `/healthz` endpoint on `METRICS_ADDRESS`, for liveness and readiness probes.
- Read, write and idle timeouts on the metrics server.
- Tests for checksum verification, timeouts, payload format, configuration and metrics routing, and a
  `BenchmarkProduce` benchmark.
- [gosec](https://github.com/securego/gosec) security scan (v2.30.0, test files included) as its own CI job, `gosec`, which
  the `test` job depends on.
- Helm chart (0.2.0): `producer.workers` and `producer.requestTimeout`, default resource requests and limits,
  `GOMEMLIMIT`, and `logLevel`, `enablePprof`, `goMemLimit` and `extraEnv` values.

### Changed

- Go 1.27 (from 1.22), in `go.mod`, CI and the Docker build. Since Go 1.25 the runtime sizes `GOMAXPROCS` from
  the container's CPU limit.
- **Logging uses the standard library's `log/slog` instead of zerolog**, which is no longer a dependency. Logs are
  still JSON lines on standard error with nanosecond RFC 3339 timestamps, but the message key is `msg` instead of
  `message`, levels are upper case (`INFO`), errors are under `error`, and fatal errors are logged at `ERROR`
  before the program exits with status 1. `LOG_LEVEL` no longer accepts zerolog's `trace`, `fatal`, `panic` or
  `disabled`.
- **Payloads are no longer logged by default**: the effective log level was `debug`, which logged every payload
  and response; it is now `info`. Set `LOG_LEVEL=debug` to log them.
- Payloads are written straight into a reused buffer instead of through `json.Marshal`; the bytes are identical.
- Requests go through one shared HTTP client that keeps an idle connection per worker, instead of the deprecated
  `golang.org/x/net/context/ctxhttp`, which is no longer a dependency.
- Only the first 33 bytes of a response are kept to compare against the checksum; the rest is discarded.
- Prometheus counters are plain counters instead of label-less counter vectors; metric names are unchanged.
- The Docker image is a static, stripped binary built with `golang:1.27-trixie` and run on
  `gcr.io/distroless/static-debian13:nonroot`, with dependencies downloaded in a cached layer.
- Helm chart: probes use `/healthz` instead of `/metrics`, and the metrics port is passed to the application as
  `METRICS_ADDRESS`. `producer.primebits` is a number instead of a string.

### Removed

- Helm chart: the `http` container and Service port and `service.port`. Nothing listened on it; the ingress now
  points at the metrics port.

### Fixed

- An invalid `PRIMEBITS` (such as `0` or a non-number) stopped the program on its first payload; it now falls back
  to the default with a warning.
- The Helm chart's `helm test` hook always failed, because it connected to the unused `http` port.

## Initial development (2024-11-11 – 2024-11-13)

### Added

- Program that POSTs JSON payloads with a timestamp and a random prime to `CONSUMER` in an endless loop, and
  verifies that the response is their raw SHA256 checksum.
- Prometheus metrics `datalounges_producer_requests_total` and `datalounges_producer_bytes_total` on
  `METRICS_ADDRESS`.
- Dockerfile and a GitHub Actions pipeline that tests the code and builds and pushes multi-platform images.
- Helm chart (0.1.0).
