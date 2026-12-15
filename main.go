package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"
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
	setupLogging(os.Stderr)

	var config = NewConfig()
	logLevel.Set(config.LogLevel)
	slog.Debug("Configuration", "config", config)

	producer := NewProducer(config)
	for range config.Workers {
		go producer.Run(context.Background())
	}
	slog.Info("Producing", "consumer", config.Consumer, "workers", config.Workers, "primeBits", config.PrimeBits)

	metricsServer := NewServer(config.MetricsAddress, MetricsMux(config.EnablePprof))
	err := metricsServer.ListenAndServe()
	fatal("Could not expose Prometheus metrics", "address", config.MetricsAddress, "error", err)
}
