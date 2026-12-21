package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/achievements"
	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/personaldigest"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/telegram/engagement"
)

const TypePing = "filmony:ping"

// PingPayload is a minimal task body for connectivity checks.
type PingPayload struct {
	Message string `json:"message"`
}

// Register mounts default task handlers on the mux.
func Register(mux *asynq.ServeMux, logger *slog.Logger, pool *pgxpool.Pool, botToken, botUsername, redisURL string) {
	env := engagement.Env{Pool: pool, BotToken: botToken, BotUsername: botUsername}
	registerTelegramTasks(mux, logger, env)
	registerBatchTasks(mux, logger, pool, botToken, botUsername)
	registerMediaNewsTasks(mux, logger, pool, redisURL)

	mux.HandleFunc(TypePing, func(ctx context.Context, t *asynq.Task) error {
		var p PingPayload
		if len(t.Payload()) > 0 {
			if err := json.Unmarshal(t.Payload(), &p); err != nil {
				return fmt.Errorf("decode ping payload: %w", err)
			}
		}
		logger.Info("asynq ping", "message", p.Message)
		return nil
	})
}

func registerBatchTasks(mux *asynq.ServeMux, logger *slog.Logger, pool *pgxpool.Pool, botToken, botUsername string) {
	mux.HandleFunc(jobs.TypeAchievementRarityRecalculate, func(ctx context.Context, _ *asynq.Task) error {
		if err := achievements.RecalculateRarity(ctx, db.New(pool), nil); err != nil {
			logger.Error("recalculate_achievement_rarity", "err", err)
		}
		return nil
	})
	mux.HandleFunc(jobs.TypePersonalDigestSendWeekly, func(ctx context.Context, _ *asynq.Task) error {
		if err := personaldigest.RunWeeklyBatch(ctx, pool, botToken, botUsername); err != nil {
			logger.Error("personal_digest_weekly", "err", err)
		}
		return nil
	})
	mux.HandleFunc(jobs.TypePersonalDigestSendMonthly, func(ctx context.Context, _ *asynq.Task) error {
		if err := personaldigest.RunMonthlyBatch(ctx, pool, botToken, botUsername); err != nil {
			logger.Error("personal_digest_monthly", "err", err)
		}
		return nil
	})
}

// NewServer creates an Asynq server from Redis URL.
func NewServer(redisURL string, logger *slog.Logger, pool *pgxpool.Pool, botToken, botUsername string) (*asynq.Server, *asynq.ServeMux, error) {
	opt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		return nil, nil, fmt.Errorf("parse redis: %w", err)
	}
	srv := asynq.NewServer(opt, asynq.Config{
		Concurrency: 4,
		Queues: map[string]int{
			"default": 1,
		},
	})
	mux := asynq.NewServeMux()
	Register(mux, logger, pool, botToken, botUsername, redisURL)
	return srv, mux, nil
}
