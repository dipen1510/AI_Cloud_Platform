package main

import (
	"log/slog"
	"os"

	"github.com/dipen1510/ai-cloud-platform/internal/config"
	"github.com/dipen1510/ai-cloud-platform/internal/telemetry"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger, err := telemetry.NewLogger(telemetry.Loggerconfig{
		ServiceName: cfg.ServiceName,
		Environment: cfg.Environment,
		Level:       cfg.Log.Level,
		Format:      cfg.Log.Format,
	})
	if err != nil {
		slog.Error("failed to initialize logger", slog.String("error", err.Error()))
		os.Exit(1)
	}

	slog.SetDefault(logger)

	logger.Info(
		"application starting",
		slog.String("address", cfg.Server.Address()),
		slog.Duration(
			"shutdown_timeout",
			cfg.Server.ShutdownTimeout,
		),
		slog.String(
			"temporal_namespace",
			cfg.Temporal.Namespace,
		),
		slog.String(
			"temporal_task_queue",
			cfg.Temporal.TaskQueue,
		),
		slog.String("host", cfg.Database.Host),
		slog.Int("port", cfg.Database.Port),
		slog.String("database", cfg.Database.Name),
		slog.String("ssl_mode", cfg.Database.SSLMode),
	)
}
