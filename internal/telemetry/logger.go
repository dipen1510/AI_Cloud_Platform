package telemetry

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

type Loggerconfig struct {
	ServiceName string
	Environment string
	Level       string
	Format      string
	Output      io.Writer
}

func NewLogger(cfg Loggerconfig) (*slog.Logger, error) {
	level, err := parseLogLeve(cfg.Level)
	if err != nil {
		return nil, err
	}

	output := cfg.Output
	if output == nil {
		output = os.Stdout
	}
	handlerOptions := &slog.HandlerOptions{
		Level: level,
	}
	var handler slog.Handler

	switch strings.ToLower(strings.TrimSpace(cfg.Format)) {
	case "", "json":
		handler = slog.NewJSONHandler(output, handlerOptions)
	case "text":
		handler = slog.NewTextHandler(output, handlerOptions)
	default:
		return nil, fmt.Errorf("unsupported log format: %q", cfg.Format)
	}

	logger := slog.New(handler).With(
		slog.String("service", cfg.ServiceName),
		slog.String("environment", cfg.Environment),
	)

	return logger, nil
}

func parseLogLeve(value string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	case "info":
		return slog.LevelInfo, nil
	default:
		return slog.LevelInfo, fmt.Errorf("unsupported log level: %q", value)
	}
}
