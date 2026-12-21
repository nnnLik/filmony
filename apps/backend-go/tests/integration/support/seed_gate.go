package support

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/auth"
)

// InsertGateRequest creates gate_access_request row and returns id + gate session JWT.
func InsertGateRequest(t *testing.T, pool *pgxpool.Pool, secret string, telegramUserID int64) (uuid.UUID, string) {
	t.Helper()
	ctx := context.Background()
	id := uuid.New()
	_, err := pool.Exec(ctx, `
INSERT INTO gate_access_request (id, telegram_user_id, username, first_name)
VALUES ($1, $2, $3, $4)`,
		id, telegramUserID, "gate_user", "Gate")
	if err != nil {
		t.Fatalf("insert gate_access_request: %v", err)
	}
	tok, err := auth.IssueGateSessionJWT(secret, id, 3600)
	if err != nil {
		t.Fatalf("gate jwt: %v", err)
	}
	return id, tok
}
