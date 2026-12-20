package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/medianews"
)

func registerMediaNewsTasks(mux *asynq.ServeMux, logger *slog.Logger, pool *pgxpool.Pool, redisURL string) {
	enqueuer := jobs.New(redisURL, logger)
	mux.HandleFunc(jobs.TypeMediaNewsPollRSS, func(ctx context.Context, _ *asynq.Task) error {
		if pool == nil {
			logger.Error("media_news.poll_rss", "err", "postgres pool is nil")
			return nil
		}
		if err := medianews.PollAllSources(ctx, pool); err != nil {
			logger.Error("media_news.poll_rss", "err", err)
		}
		if err := enqueuer.EnqueueJSONIn(ctx, jobs.TypeMediaNewsPollRSS, struct{}{}, 5*time.Minute); err != nil {
			logger.Error("media_news.poll_rss reschedule", "err", err)
		}
		return nil
	})
}
