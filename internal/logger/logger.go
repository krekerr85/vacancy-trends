package logger

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

func New(service string) zerolog.Logger {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	l := zerolog.New(os.Stdout).With().Timestamp().Str("service", service).Logger()
	return l
}

// NewFetcher writes JSON lines to logFile (for cmd/logpretty / jq) and human-readable lines to stdout.
// If logFile is empty, only stdout (ConsoleWriter) is used.
func NewFetcher(service, logFile string) (zerolog.Logger, func(), error) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	cw := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}
	path := strings.TrimSpace(logFile)
	if path == "" {
		l := zerolog.New(cw).With().Timestamp().Str("service", service).Logger()
		return l, func() {}, nil
	}
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return zerolog.Logger{}, nil, err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return zerolog.Logger{}, nil, err
	}
	multi := zerolog.MultiLevelWriter(cw, f)
	l := zerolog.New(multi).With().Timestamp().Str("service", service).Logger()
	return l, func() { _ = f.Close() }, nil
}
