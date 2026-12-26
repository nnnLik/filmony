package cards

import "strings"

const (
	audioPrefix       = "user_media/movie_card_audio/"
	legacyAudioPrefix = "card-audio/"
	coverPrefix       = "user_media/user_card_covers/"
)

// IsSafeMediaKey mirrors utils.user_card_media_key.is_safe_user_card_media_key.
func IsSafeMediaKey(key string) bool {
	k := strings.TrimSpace(strings.TrimLeft(key, "/"))
	if k == "" || strings.Contains(k, "..") {
		return false
	}
	return strings.HasPrefix(k, audioPrefix) || strings.HasPrefix(k, legacyAudioPrefix) || strings.HasPrefix(k, coverPrefix)
}
