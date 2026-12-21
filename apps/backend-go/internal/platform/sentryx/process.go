package sentryx

import (
	"log/slog"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
)

// ConfigureFromConfig initializes Sentry for the current process.
func ConfigureFromConfig(cfg config.Config, logger *slog.Logger) bool {
	enabled, err := Init(Options{
		DSN:              cfg.SentryDSN,
		Environment:      cfg.AppEnv,
		Release:          cfg.SentryRelease,
		IsProduction:     cfg.IsProduction(),
		TracesSampleRate: cfg.SentryTracesSampleRate,
		TelegramBotToken: cfg.TelegramBotToken,
	})
	if err != nil {
		logger.Error("sentry init failed", "err", err)
		return false
	}
	if enabled {
		logger.Info("sentry enabled", "environment", cfg.AppEnv)
	}
	return enabled
}
