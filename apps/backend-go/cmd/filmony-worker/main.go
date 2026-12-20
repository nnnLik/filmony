package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/log"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	"github.com/filmony/filmony/backend-go/internal/platform/sentryx"
	"github.com/filmony/filmony/backend-go/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	logger := log.New(cfg.LogLevel)
	_ = sentryx.ConfigureFromConfig(cfg, logger)
	defer sentryx.Flush()

	if cfg.RedisURL == "" {
		logger.Info("REDIS_URL not set; exiting (Asynq requires Redis)")
		os.Exit(0)
	}

	var raw *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL)
		if err != nil {
			logger.Error("postgres", "err", err)
			os.Exit(1)
		}
		defer pool.Close()
		raw = pool.Pool
	}

	srv, mux, err := worker.NewServer(cfg.RedisURL, logger, raw, cfg.TelegramBotToken, cfg.TelegramBotUsername)
	if err != nil {
		logger.Error("worker init failed", "err", err)
		os.Exit(1)
	}

	if raw != nil && cfg.RedisURL != "" {
		enqueuer := jobs.New(cfg.RedisURL, logger)
		if err := enqueuer.EnqueueJSONIn(context.Background(), jobs.TypeMediaNewsPollRSS, struct{}{}, 0); err != nil {
			logger.Error("media news poll enqueue", "err", err)
		}
	}

	go func() {
		if err := srv.Run(mux); err != nil {
			logger.Error("asynq server stopped", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	srv.Shutdown()
	logger.Info("worker stopped")
}
