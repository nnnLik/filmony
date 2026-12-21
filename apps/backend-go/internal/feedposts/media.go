package feedposts

import "strings"

// IsSafeMediaKey mirrors utils.feed_post_media_key.is_safe_feed_post_media_key.
func IsSafeMediaKey(key string) bool {
	k := strings.TrimSpace(strings.TrimPrefix(key, "/"))
	if k == "" || strings.Contains(k, "..") {
		return false
	}
	return strings.HasPrefix(k, "user_media/feed_posts/") ||
		strings.HasPrefix(k, "user_media/movie_card_comments/")
}
