package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/medianews"
	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
)

func registerMediaNewsTasks(mux *asynq.ServeMux, logger *slog.Logger, pool *pgxpool.Pool, redisURL string) {
	enqueuer := jobs.New(redisURL, logger)
	mux.HandleFunc(jobs.TypeMediaNewsPollRSS, func(ctx context.Context, _ *asynq.Task) error {
		if pool == nil {
			logger.Error("media_news.poll_rss", "err", "postgres pool is nil")
			return nil
		}
		changed, err := medianews.PollAllSources(ctx, pool)
		if err != nil {
			logger.Error("media_news.poll_rss", "err", err)
		} else if changed {
			redisClient, rerr := platformredis.NewOptional(ctx, redisURL)
			if rerr != nil {
				logger.Error("media_news.poll_rss feed head bump skip", "err", rerr)
			} else if redisClient != nil {
				defer redisClient.Close()
				globalhead.New(redisClient).Bump(ctx)
			}
		}
		if err := enqueuer.EnqueueJSONIn(ctx, jobs.TypeMediaNewsPollRSS, struct{}{}, 5*time.Minute); err != nil {
			logger.Error("media_news.poll_rss reschedule", "err", err)
		}
		return nil
	})
}
