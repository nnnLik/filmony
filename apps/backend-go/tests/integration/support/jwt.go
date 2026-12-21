package support

import (
	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/auth"
)

// IssueJWT issues a bearer token for an existing user id.
func IssueJWT(secret string, userID uuid.UUID) (string, error) {
	return auth.IssueSessionJWT(secret, userID, 3600)
}
