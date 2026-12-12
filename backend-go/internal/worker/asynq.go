package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/telegram"
)

const TypePing = "filmony:ping"

// PingPayload is a minimal task body for connectivity checks.
type PingPayload struct {
	Message string `json:"message"`
}

// Register mounts default task handlers on the mux.
func Register(mux *asynq.ServeMux, logger *slog.Logger, pool *pgxpool.Pool, botToken string) {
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
	deliver := func(_ context.Context, t *asynq.Task) error {
		var p struct {
			UserID uuid.UUID `json:"user_id"`
			Text   string    `json:"text"`
		}
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		if err := telegram.NotifyUser(context.Background(), pool, botToken, p.UserID, p.Text); err != nil {
			logger.Error("telegram notify", "err", err)
			return err
		}
		return nil
	}
	mux.HandleFunc(jobs.TypeTelegramNotify, deliver)
	mux.HandleFunc(jobs.TypeAchievementDM, deliver)
}

// NewServer creates an Asynq server from Redis URL.
func NewServer(redisURL string, logger *slog.Logger, pool *pgxpool.Pool, botToken string) (*asynq.Server, *asynq.ServeMux, error) {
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
	Register(mux, logger, pool, botToken)
	return srv, mux, nil
}
