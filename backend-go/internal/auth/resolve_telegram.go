package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/user"
)

// ResolveAuthResult is member or gate-pending login outcome.
type ResolveAuthResult struct {
	AccountKind   string    // member | gate_pending
	AccessToken   string
	UserID        *uuid.UUID
	GateRequestID *uuid.UUID
	Profile       TelegramProfile
}

// ResolveTelegramAuth issues session JWT for member or gate session for pending applicant.
func ResolveTelegramAuth(ctx context.Context, pool *pgxpool.Pool, jwtSecret string, profile TelegramProfile) (ResolveAuthResult, error) {
	var userID uuid.UUID
	err := pool.QueryRow(ctx, `
SELECT id FROM "user" WHERE telegram_user_id = $1`, profile.TelegramUserID).Scan(&userID)
	if err == nil {
		tok, err := IssueSessionJWT(jwtSecret, userID, 0)
		if err != nil {
			return ResolveAuthResult{}, err
		}
		return ResolveAuthResult{
			AccountKind: "member",
			AccessToken: tok,
			UserID:      &userID,
			Profile:     profile,
		}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return ResolveAuthResult{}, err
	}

	gateID, err := upsertGateAccessRequest(ctx, pool, profile)
	if err != nil {
		return ResolveAuthResult{}, err
	}
	tok, err := IssueGateSessionJWT(jwtSecret, gateID, 0)
	if err != nil {
		return ResolveAuthResult{}, err
	}
	return ResolveAuthResult{
		AccountKind:   "gate_pending",
		AccessToken:   tok,
		GateRequestID: &gateID,
		Profile:       profile,
	}, nil
}

func upsertGateAccessRequest(ctx context.Context, pool *pgxpool.Pool, profile TelegramProfile) (uuid.UUID, error) {
	var existing uuid.UUID
	err := pool.QueryRow(ctx, `
SELECT id FROM gate_access_request WHERE telegram_user_id = $1`, profile.TelegramUserID).Scan(&existing)
	if err == nil {
		_, err = pool.Exec(ctx, `
UPDATE gate_access_request
SET username = $2, first_name = $3, last_name = $4, photo_url = $5, language_code = $6, updated_at = now()
WHERE id = $1`,
			existing, profile.Username, profile.FirstName, profile.LastName, profile.PhotoURL, profile.LanguageCode)
		if err != nil {
			return uuid.Nil, err
		}
		return existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	id := uuid.New()
	_, err = pool.Exec(ctx, `
INSERT INTO gate_access_request (id, telegram_user_id, username, first_name, last_name, photo_url, language_code)
VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		id, profile.TelegramUserID, profile.Username, profile.FirstName, profile.LastName, profile.PhotoURL, profile.LanguageCode)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// ApproveGateAccessRequest promotes gate row to user (developer action).
func ApproveGateAccessRequest(ctx context.Context, pool *pgxpool.Pool, gateRequestID uuid.UUID) (user.Profile, error) {
	var profile TelegramProfile
	err := pool.QueryRow(ctx, `
SELECT telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM gate_access_request WHERE id = $1`, gateRequestID).Scan(
		&profile.TelegramUserID, &profile.Username, &profile.FirstName, &profile.LastName, &profile.PhotoURL, &profile.LanguageCode,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.Profile{}, ErrGateRequestNotFound
	}
	if err != nil {
		return user.Profile{}, err
	}

	u, err := UpsertTelegramUser(ctx, pool, profile)
	if err != nil {
		return user.Profile{}, err
	}
	tag, err := pool.Exec(ctx, `DELETE FROM gate_access_request WHERE id = $1`, gateRequestID)
	if err != nil {
		return user.Profile{}, err
	}
	if tag.RowsAffected() == 0 {
		return user.Profile{}, ErrGateRequestNotFound
	}
	return u, nil
}

// ErrGateRequestNotFound when gate id is missing.
var ErrGateRequestNotFound = errors.New("gate request not found")

// UpsertTelegramUser creates or updates a member row from Telegram profile.
func UpsertTelegramUser(ctx context.Context, pool *pgxpool.Pool, profile TelegramProfile) (user.Profile, error) {
	var p user.Profile
	err := pool.QueryRow(ctx, `
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM "user" WHERE telegram_user_id = $1`, profile.TelegramUserID).Scan(
		&p.ID, &p.TelegramUserID, &p.Username, &p.FirstName, &p.LastName, &p.PhotoURL, &p.LanguageCode,
	)
	if err == nil {
		_, err = pool.Exec(ctx, `
UPDATE "user"
SET username = $2, first_name = $3, last_name = $4,
    photo_url = CASE WHEN photo_url LIKE 'user_media/avatars/%' THEN photo_url ELSE $5 END,
    language_code = $6, updated_at = now()
WHERE id = $1`,
			p.ID, profile.Username, profile.FirstName, profile.LastName, profile.PhotoURL, profile.LanguageCode)
		if err != nil {
			return user.Profile{}, err
		}
		return GetByID(ctx, pool, p.ID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return user.Profile{}, err
	}
	id := uuid.New()
	slug := fmt.Sprintf("u%d", profile.TelegramUserID)
	err = pool.QueryRow(ctx, `
INSERT INTO "user" (id, telegram_user_id, profile_slug, username, first_name, last_name, photo_url, language_code)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, telegram_user_id, username, first_name, last_name, photo_url, language_code`,
		id, profile.TelegramUserID, slug, profile.Username, profile.FirstName, profile.LastName, profile.PhotoURL, profile.LanguageCode,
	).Scan(&p.ID, &p.TelegramUserID, &p.Username, &p.FirstName, &p.LastName, &p.PhotoURL, &p.LanguageCode)
	return p, err
}

// GetByID re-exports user lookup for auth package callers.
func GetByID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (user.Profile, error) {
	const q = `
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM "user" WHERE id = $1`
	var p user.Profile
	err := pool.QueryRow(ctx, q, id).Scan(
		&p.ID, &p.TelegramUserID, &p.Username, &p.FirstName, &p.LastName, &p.PhotoURL, &p.LanguageCode,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.Profile{}, user.ErrNotFound
	}
	return p, err
}