package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/kinopoisk"
	"github.com/filmony/filmony/backend-go/internal/platform/log"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
	"github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/internal/platform/sentryx"
	transporthttp "github.com/filmony/filmony/backend-go/internal/transport/http"
	"github.com/filmony/filmony/backend-go/internal/transport/http/api"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	logger := log.New(cfg.LogLevel)
	sentryEnabled := sentryx.ConfigureFromConfig(cfg, logger)
	defer sentryx.Flush()

	ctx := context.Background()
	var dbPool *postgres.Pool
	if cfg.DatabaseURL == "" {
		if cfg.IsProduction() {
			logger.Error("DATABASE_URL is required in production")
			os.Exit(1)
		}
	} else {
		dbPool, err = postgres.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			logger.Error("postgres unavailable", "err", err)
			os.Exit(1)
		}
		defer dbPool.Close()
	}

	redisClient, err := platformredis.NewOptional(ctx, cfg.RedisURL)
	if err != nil {
		logger.Warn("redis not configured or unreachable", "err", err)
	}
	_ = s3.NewOptional(cfg.S3Endpoint, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Bucket)

	var kpClient *kinopoisk.Client
	if cfg.Kinopoisk.BaseURL != "" && cfg.Kinopoisk.APIKey != "" {
		kpClient = kinopoisk.NewClient(cfg.Kinopoisk.BaseURL, cfg.Kinopoisk.APIKey)
	}
	var rawgClient *rawg.Client
	if cfg.Rawg.APIKey != "" {
		rawgClient = rawg.NewClient(cfg.Rawg.BaseURL, cfg.Rawg.APIKey)
	}

	deps := api.Deps{
		Logger:              logger,
		DB:                  dbPool,
		Redis:               redisClient,
		FeedHead:            globalhead.New(redisClient),
		IsProd:              cfg.IsProduction(),
		Flags:               cfg.FeatureFlags,
		Reaction:            cfg.ReactionMedia,
		Kinopoisk:           kpClient,
		RAWG:                rawgClient,
		TelegramBotToken:    cfg.TelegramBotToken,
		TelegramBotUsername: cfg.TelegramBotUsername,
		Jobs:                jobs.New(cfg.RedisURL, logger),
		Auth: auth.MiddlewareConfig{
			JWTSecret:            cfg.AuthJWTSecret,
			SessionCookieName:    cfg.SessionCookieName,
			SessionMaxAgeSeconds: cfg.SessionMaxAgeSeconds,
		},
		CORSAllowOrigins:  cfg.CORSAllowOrigins,
		FrontendSentryDSN: cfg.FrontendSentryDSN,
	}
	if err := deps.InitReactionStore(); err != nil {
		logger.Warn("reaction rustfs client", "err", err)
	}

	srv := transporthttp.NewServer(cfg.HTTPAddr, logger, deps, sentryx.HTTPWrap(sentryEnabled))

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			logger.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", "err", err)
	}
}
