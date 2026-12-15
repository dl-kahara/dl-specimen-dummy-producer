package main

import (
	"log/slog"
	"os"
	"strconv"
	"time"
)

const (
	DefaultPrimeBits      = 4096
	DefaultConsumer       = "http://localhost:8080"
	DefaultMetricsAddress = ":9108"
	DefaultWorkers        = 1
	DefaultRequestTimeout = time.Second
	DefaultLogLevel       = slog.LevelInfo
)

type Config struct {
	PrimeBits      int
	Consumer       string
	MetricsAddress string
	Workers        int
	RequestTimeout time.Duration
	LogLevel       slog.Level
	EnablePprof    bool
}

func NewConfig() *Config {
	config := Config{
		PrimeBits:      DefaultPrimeBits,
		Consumer:       DefaultConsumer,
		MetricsAddress: DefaultMetricsAddress,
		Workers:        DefaultWorkers,
		RequestTimeout: DefaultRequestTimeout,
		LogLevel:       DefaultLogLevel,
	}

	if primeBits := os.Getenv("PRIMEBITS"); primeBits != "" {
		// crypto/rand.Prime needs at least 2 bits.
		if bits, err := strconv.Atoi(primeBits); err == nil && bits >= 2 {
			config.PrimeBits = bits
		} else {
			slog.Warn("Invalid prime size, using default", "PRIMEBITS", primeBits)
		}
	}

	if consumer := os.Getenv("CONSUMER"); consumer != "" {
		config.Consumer = consumer
	}

	if metricsAddress := os.Getenv("METRICS_ADDRESS"); metricsAddress != "" {
		config.MetricsAddress = metricsAddress
	}

	if workers := os.Getenv("WORKERS"); workers != "" {
		if n, err := strconv.Atoi(workers); err == nil && n > 0 {
			config.Workers = n
		} else {
			slog.Warn("Invalid number of workers, using default", "WORKERS", workers)
		}
	}

	if requestTimeout := os.Getenv("REQUEST_TIMEOUT"); requestTimeout != "" {
		if d, err := time.ParseDuration(requestTimeout); err == nil && d > 0 {
			config.RequestTimeout = d
		} else {
			slog.Warn("Invalid request timeout, using default", "REQUEST_TIMEOUT", requestTimeout)
		}
	}

	if levelName := os.Getenv("LOG_LEVEL"); levelName != "" {
		// Accepts debug, info, warn and error, in any case.
		var level slog.Level
		if err := level.UnmarshalText([]byte(levelName)); err == nil {
			config.LogLevel = level
		} else {
			slog.Warn("Invalid log level, using default", "LOG_LEVEL", levelName, "error", err)
		}
	}

	config.EnablePprof, _ = strconv.ParseBool(os.Getenv("ENABLE_PPROF"))

	return &config
}
