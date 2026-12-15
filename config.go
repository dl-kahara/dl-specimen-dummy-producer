package main

import (
	"os"
	"strconv"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	DefaultPrimeBits      = 4096
	DefaultConsumer       = "http://localhost:8080"
	DefaultMetricsAddress = ":9108"
	DefaultWorkers        = 1
	DefaultRequestTimeout = time.Second
	DefaultLogLevel       = zerolog.InfoLevel
)

type Config struct {
	PrimeBits      int
	Consumer       string
	MetricsAddress string
	Workers        int
	RequestTimeout time.Duration
	LogLevel       zerolog.Level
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
			log.Warn().Str("PRIMEBITS", primeBits).Msg("Invalid prime size, using default")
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
			log.Warn().Str("WORKERS", workers).Msg("Invalid number of workers, using default")
		}
	}

	if requestTimeout := os.Getenv("REQUEST_TIMEOUT"); requestTimeout != "" {
		if d, err := time.ParseDuration(requestTimeout); err == nil && d > 0 {
			config.RequestTimeout = d
		} else {
			log.Warn().Str("REQUEST_TIMEOUT", requestTimeout).Msg("Invalid request timeout, using default")
		}
	}

	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		if level, err := zerolog.ParseLevel(logLevel); err == nil {
			config.LogLevel = level
		} else {
			log.Warn().Err(err).Str("LOG_LEVEL", logLevel).Msg("Invalid log level, using default")
		}
	}

	config.EnablePprof, _ = strconv.ParseBool(os.Getenv("ENABLE_PPROF"))

	return &config
}
