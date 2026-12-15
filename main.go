package main

import (
	"context"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		// Long enough for a 30-second /debug/pprof/profile.
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}

func main() {
	zerolog.TimeFieldFormat = time.RFC3339Nano

	var config = NewConfig()
	zerolog.SetGlobalLevel(config.LogLevel)
	log.Debug().Any("config", config).Msg("")

	producer := NewProducer(config)
	for range config.Workers {
		go producer.Run(context.Background())
	}
	log.Info().Str("consumer", config.Consumer).Int("workers", config.Workers).Int("primeBits", config.PrimeBits).Msg("Producing")

	metricsServer := NewServer(config.MetricsAddress, MetricsMux(config.EnablePprof))
	err := metricsServer.ListenAndServe()
	log.Fatal().Err(err).Str("address", config.MetricsAddress).Msg("Could not expose Prometheus metrics")
}
