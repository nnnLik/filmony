package jobs

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/hibiken/asynq"
)

const (
	TypeTelegramNotify = "filmony:telegram:notify"
	TypeAchievementDM  = "filmony:achievements:notify"
)

// Enqueuer sends background work to Asynq when Redis is configured.
type Enqueuer struct {
	client *asynq.Client
	log    *slog.Logger
}

// New returns an enqueuer. redisURL empty means log-only.
func New(redisURL string, log *slog.Logger) *Enqueuer {
	if log == nil {
		log = slog.Default()
	}
	if redisURL == "" {
		return &Enqueuer{log: log}
	}
	opt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		log.Error("asynq redis", "err", err)
		return &Enqueuer{log: log}
	}
	return &Enqueuer{client: asynq.NewClient(opt), log: log}
}

// EnqueueJSON schedules a task. Missing Redis logs and returns nil.
func (e *Enqueuer) EnqueueJSON(ctx context.Context, taskType string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if e == nil || e.client == nil {
		e.log.Info("job skipped (no redis)", "type", taskType)
		return nil
	}
	_, err = e.client.EnqueueContext(ctx, asynq.NewTask(taskType, body))
	return err
}
