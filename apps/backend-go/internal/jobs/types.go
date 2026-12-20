package jobs

// Legacy simple notify types (deprecated; prefer Celery-named types below).
const (
	TypeTelegramNotify = "filmony:telegram:notify"
	TypeAchievementDM  = "filmony:achievements:notify"
)

// Asynq task types — names match legacy Celery registration for operator parity.
const (
	TypeAchievementsNotifyUnlocked = "tasks.achievements.notify_unlocked"

	TypeTelegramNotifyCommentReply             = "tasks.telegram_engagement.notify_comment_reply"
	TypeTelegramNotifyMovieCardRootComment     = "tasks.telegram_engagement.notify_movie_card_root_comment"
	TypeTelegramNotifyFeedPostRootComment      = "tasks.telegram_engagement.notify_feed_post_root_comment"
	TypeTelegramNotifyFeedPostCommentReply     = "tasks.telegram_engagement.notify_feed_post_comment_reply"
	TypeTelegramNotifyReactionAdded            = "tasks.telegram_engagement.notify_reaction_added"
	TypeTelegramDeliverSharedMovieCard         = "tasks.telegram_engagement.deliver_shared_movie_card"
	TypeTelegramDeliverTasteQuizComplete       = "tasks.telegram_engagement.deliver_taste_quiz_complete_notification"
	TypeTelegramNotifyFollowersNewUserCard     = "tasks.telegram_engagement.notify_followers_new_user_card"
	TypeTelegramNotifyFollowersNewFeedPost     = "tasks.telegram_engagement.notify_followers_new_feed_post"
	TypeTelegramNotifyFeedPostMentions         = "tasks.telegram_engagement.notify_feed_post_mentions"
	TypeTelegramNotifyMovieCardCommentMentions = "tasks.telegram_engagement.notify_movie_card_comment_mentions"
	TypeTelegramNotifyFeedPostCommentMentions  = "tasks.telegram_engagement.notify_feed_post_comment_mentions"

	TypeAchievementRarityRecalculate = "tasks.achievement_rarity.recalculate_achievement_rarity"

	TypePersonalDigestSendWeekly  = "tasks.personal_digest.send_weekly_personal_digests"
	TypePersonalDigestSendMonthly = "tasks.personal_digest.send_monthly_personal_digests"

	TypeMediaNewsPollRSS = "tasks.media_news.poll_rss"
)
