package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"

	"github.com/filmony/filmony/backend-go/internal/jobs"
)

const TypePing = "filmony:ping"

// PingPayload is a minimal task body for connectivity checks.
type PingPayload struct {
	Message string `json:"message"`
}

// Register mounts default task handlers on the mux.
func Register(mux *asynq.ServeMux, logger *slog.Logger) {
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
	logTask := func(taskType string) func(context.Context, *asynq.Task) error {
		return func(_ context.Context, t *asynq.Task) error {
			logger.Info("asynq task", "type", taskType, "bytes", len(t.Payload()))
			return nil
		}
	}
	mux.HandleFunc(jobs.TypeTelegramNotify, logTask(jobs.TypeTelegramNotify))
	mux.HandleFunc(jobs.TypeAchievementDM, logTask(jobs.TypeAchievementDM))
}

// NewServer creates an Asynq server from Redis URL.
func NewServer(redisURL string, logger *slog.Logger) (*asynq.Server, *asynq.ServeMux, error) {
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
	Register(mux, logger)
	return srv, mux, nil
}