package logger

import (
	"io"
	"log/slog"
)

func NewLogger(output io.Writer, level slog.Level, json bool) *slog.Logger {
	jsonHandler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: level,
	})
	textHandler := slog.NewTextHandler(output, &slog.HandlerOptions{
		Level: level,
	})
	if json {
		return slog.New(jsonHandler)
	}
	return slog.New(textHandler)
}
