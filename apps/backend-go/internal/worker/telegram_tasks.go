package worker

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/hibiken/asynq"

	"github.com/filmony/filmony/backend-go/internal/achievements"
	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/telegram/engagement"
)

func registerTelegramTasks(mux *asynq.ServeMux, logger *slog.Logger, env engagement.Env) {
	wrap := func(name string, fn func(context.Context, engagement.Env, []byte) error) func(context.Context, *asynq.Task) error {
		return func(ctx context.Context, t *asynq.Task) error {
			if err := fn(ctx, env, t.Payload()); err != nil {
				logger.Error(name, "err", err)
			}
			return nil
		}
	}

	mux.HandleFunc(jobs.TypeAchievementsNotifyUnlocked, func(ctx context.Context, t *asynq.Task) error {
		var p struct {
			UserID               string `json:"user_id"`
			AchievementSlugsJSON string `json:"achievement_slugs_json"`
		}
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return err
		}
		if err := achievements.NotifyUnlocked(ctx, db.New(env.Pool), env.Pool, env.BotToken, env.BotUsername, p.UserID, p.AchievementSlugsJSON); err != nil {
			logger.Error("notify_achievement_unlocked", "err", err)
		}
		return nil
	})

	mux.HandleFunc(jobs.TypeTelegramNotifyCommentReply, wrap("notify_comment_reply", engagement.RunNotifyCommentReply))
	mux.HandleFunc(jobs.TypeTelegramNotifyMovieCardRootComment, wrap("notify_movie_card_root_comment", engagement.RunNotifyMovieCardRootComment))
	mux.HandleFunc(jobs.TypeTelegramNotifyFeedPostRootComment, wrap("notify_feed_post_root_comment", engagement.RunNotifyFeedPostRootComment))
	mux.HandleFunc(jobs.TypeTelegramNotifyFeedPostCommentReply, wrap("notify_feed_post_comment_reply", engagement.RunNotifyFeedPostCommentReply))
	mux.HandleFunc(jobs.TypeTelegramNotifyReactionAdded, wrap("notify_reaction_added", engagement.RunNotifyReactionAdded))
	mux.HandleFunc(jobs.TypeTelegramDeliverSharedMovieCard, wrap("deliver_shared_movie_card", engagement.RunDeliverSharedMovieCard))
	mux.HandleFunc(jobs.TypeTelegramDeliverTasteQuizComplete, wrap("deliver_taste_quiz_complete", engagement.RunDeliverTasteQuizCompleteNotification))
	mux.HandleFunc(jobs.TypeTelegramNotifyFollowersNewUserCard, wrap("notify_followers_new_user_card", engagement.RunNotifyFollowersNewUserCard))
	mux.HandleFunc(jobs.TypeTelegramNotifyFollowersNewFeedPost, wrap("notify_followers_new_feed_post", engagement.RunNotifyFollowersNewFeedPost))
	mux.HandleFunc(jobs.TypeTelegramNotifyFeedPostMentions, wrap("notify_feed_post_mentions", engagement.RunNotifyFeedPostMentions))
	mux.HandleFunc(jobs.TypeTelegramNotifyMovieCardCommentMentions, wrap("notify_movie_card_comment_mentions", engagement.RunNotifyMovieCardCommentMentions))
	mux.HandleFunc(jobs.TypeTelegramNotifyFeedPostCommentMentions, wrap("notify_feed_post_comment_mentions", engagement.RunNotifyFeedPostCommentMentions))
}
