package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// IssueSessionJWT creates a token matching Python IssueSessionJwtService.
func IssueSessionJWT(secret string, userID uuid.UUID, maxAgeSeconds int64) (string, error) {
	if maxAgeSeconds <= 0 {
		maxAgeSeconds = 60 * 60 * 24 * 30
	}
	now := time.Now().Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID.String(),
		"typ": "session",
		"iat": now,
		"exp": now + maxAgeSeconds,
	})
	return token.SignedString([]byte(secret))
}
