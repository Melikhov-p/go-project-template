// Package logger настраивает slog.
package logger

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// Формат вывода логов.
const (
	FormatJSON = "json"
	FormatText = "text"
)

// Config описывает параметры логгера.
type Config struct {
	Level  string // debug, info, warn, error
	Format string // json или text
}

// New создаёт slog.Logger, пишущий в w.
func New(w io.Writer, cfg Config) (*slog.Logger, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, fmt.Errorf("parse log level %q: %w", cfg.Level, err)
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler

	switch strings.ToLower(cfg.Format) {
	case FormatJSON:
		handler = slog.NewJSONHandler(w, opts)
	case FormatText:
		handler = slog.NewTextHandler(w, opts)
	default:
		return nil, fmt.Errorf("unknown log format %q: want %q or %q", cfg.Format, FormatJSON, FormatText)
	}

	return slog.New(handler), nil
}
