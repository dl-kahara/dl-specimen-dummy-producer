package main

import (
	"io"
	"log/slog"
	"os"
	"time"
)

// logLevel is the level of the default logger; it can be changed after the
// logger is set up, so that configuration warnings are logged as JSON too.
var logLevel = new(slog.LevelVar)

// setupLogging makes the default logger write JSON lines to w, with
// timestamps in RFC 3339 format with nanoseconds.
func setupLogging(w io.Writer) {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: logLevel,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.String(slog.TimeKey, a.Value.Time().Format(time.RFC3339Nano))
			}
			return a
		},
	})
	slog.SetDefault(slog.New(handler))
}

// fatal logs msg at error level and exits the program.
func fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}
