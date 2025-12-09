// Package logging provides a structured logging utility for the application.
package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// NewLogger creates a new slog logger instance.
// The log level is parsed from the provided string (e.g., "debug", "info", "warn", "error").
// It configures the logger to output JSON format in production and text format in other environments.
// It also sets the created logger as the default for the application.
func NewLogger(logLevelStr string, output io.Writer) *slog.Logger {
	var level slog.Level
	switch strings.ToLower(logLevelStr) {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo // Default to info if invalid or unspecified
	}

	opts := &slog.HandlerOptions{
		Level: level,
		// AddSource: true, // Uncomment to include file and line number in logs
	}

	// Use JSON handler for production, Text handler for development (for readability)
	var handler slog.Handler
	if os.Getenv("APP_ENV") == "production" {
		handler = slog.NewJSONHandler(output, opts)
	} else {
		handler = slog.NewTextHandler(output, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger) // Set as default logger for the application
	return logger
}
