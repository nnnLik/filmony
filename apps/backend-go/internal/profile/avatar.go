package profile

import (
	"strings"

	"github.com/google/uuid"
)

const avatarKeyPrefix = "user_media/avatars/"

// IsSafeAvatarMediaKey validates avatar object keys for the media proxy route.
func IsSafeAvatarMediaKey(key string) bool {
	k := strings.TrimSpace(strings.TrimPrefix(key, "/"))
	if k == "" || strings.Contains(k, "..") || strings.Contains(k, "\\") || strings.Contains(k, "?") {
		return false
	}
	if !strings.HasPrefix(k, avatarKeyPrefix) {
		return false
	}
	rest := strings.TrimPrefix(k, avatarKeyPrefix)
	if rest == "" || strings.Contains(rest, "/") {
		return false
	}
	parsed, err := uuid.Parse(rest)
	return err == nil && parsed.String() == rest
}
