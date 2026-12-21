package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/user"
)

// ResolveAuthResult is member or gate-pending login outcome.
type ResolveAuthResult struct {
	AccountKind   string // member | gate_pending
	AccessToken   string
	UserID        *uuid.UUID
	GateRequestID *uuid.UUID
	Profile       TelegramProfile
}

// ResolveTelegramAuth issues session JWT for member or gate session for pending applicant.
func ResolveTelegramAuth(ctx context.Context, pool *pgxpool.Pool, jwtSecret string, profile TelegramProfile) (ResolveAuthResult, error) {
	queries := db.New(pool)
	userID, err := queries.GetUserIDByTelegramUserID(ctx, profile.TelegramUserID)
	if err == nil {
		id := fromPgUUID(userID)
		tok, err := IssueSessionJWT(jwtSecret, id, 0)
		if err != nil {
			return ResolveAuthResult{}, err
		}
		return ResolveAuthResult{
			AccountKind: "member",
			AccessToken: tok,
			UserID:      &id,
			Profile:     profile,
		}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return ResolveAuthResult{}, err
	}

	gateID, err := upsertGateAccessRequest(ctx, queries, profile)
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

func upsertGateAccessRequest(ctx context.Context, queries *db.Queries, profile TelegramProfile) (uuid.UUID, error) {
	existing, err := queries.GetGateAccessRequestIDByTelegramUserID(ctx, profile.TelegramUserID)
	if err == nil {
		id := fromPgUUID(existing)
		err = queries.UpdateGateAccessRequestProfile(ctx, db.UpdateGateAccessRequestProfileParams{
			ID:           existing,
			Username:     pgTextPtr(profile.Username),
			FirstName:    pgTextPtr(profile.FirstName),
			LastName:     pgTextPtr(profile.LastName),
			PhotoUrl:     pgTextPtr(profile.PhotoURL),
			LanguageCode: pgTextPtr(profile.LanguageCode),
		})
		if err != nil {
			return uuid.Nil, err
		}
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	id := uuid.New()
	err = queries.InsertGateAccessRequest(ctx, db.InsertGateAccessRequestParams{
		ID:             pgUUID(id),
		TelegramUserID: profile.TelegramUserID,
		Username:       pgTextPtr(profile.Username),
		FirstName:      pgTextPtr(profile.FirstName),
		LastName:       pgTextPtr(profile.LastName),
		PhotoUrl:       pgTextPtr(profile.PhotoURL),
		LanguageCode:   pgTextPtr(profile.LanguageCode),
	})
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// ApproveGateAccessRequest promotes gate row to user (developer action).
func ApproveGateAccessRequest(ctx context.Context, pool *pgxpool.Pool, gateRequestID uuid.UUID) (user.Profile, error) {
	queries := db.New(pool)
	row, err := queries.GetGateAccessRequestTelegramProfile(ctx, pgUUID(gateRequestID))
	if errors.Is(err, pgx.ErrNoRows) {
		return user.Profile{}, ErrGateRequestNotFound
	}
	if err != nil {
		return user.Profile{}, err
	}
	profile := telegramProfileFromGateRow(row)

	u, err := UpsertTelegramUser(ctx, pool, profile)
	if err != nil {
		return user.Profile{}, err
	}
	n, err := queries.DeleteGateAccessRequestByID(ctx, pgUUID(gateRequestID))
	if err != nil {
		return user.Profile{}, err
	}
	if n == 0 {
		return user.Profile{}, ErrGateRequestNotFound
	}
	return u, nil
}

// ErrGateRequestNotFound when gate id is missing.
var ErrGateRequestNotFound = errors.New("gate request not found")

// UpsertTelegramUser creates or updates a member row from Telegram profile.
func UpsertTelegramUser(ctx context.Context, pool *pgxpool.Pool, profile TelegramProfile) (user.Profile, error) {
	queries := db.New(pool)
	row, err := queries.GetUserAuthProfileByTelegramUserID(ctx, profile.TelegramUserID)
	if err == nil {
		p := userProfileFromTelegramRow(row)
		err = queries.UpdateUserFromTelegramProfile(ctx, db.UpdateUserFromTelegramProfileParams{
			ID:           row.ID,
			Username:     pgTextPtr(profile.Username),
			FirstName:    pgTextPtr(profile.FirstName),
			LastName:     pgTextPtr(profile.LastName),
			PhotoUrl:     pgTextPtr(profile.PhotoURL),
			LanguageCode: pgTextPtr(profile.LanguageCode),
		})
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
	inserted, err := queries.InsertUserFromTelegramProfile(ctx, db.InsertUserFromTelegramProfileParams{
		ID:             pgUUID(id),
		TelegramUserID: profile.TelegramUserID,
		ProfileSlug:    slug,
		Username:       pgTextPtr(profile.Username),
		FirstName:      pgTextPtr(profile.FirstName),
		LastName:       pgTextPtr(profile.LastName),
		PhotoUrl:       pgTextPtr(profile.PhotoURL),
		LanguageCode:   pgTextPtr(profile.LanguageCode),
	})
	if err != nil {
		return user.Profile{}, err
	}
	return userProfileFromInsertRow(inserted), nil
}

// GetByID re-exports user lookup for auth package callers.
func GetByID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (user.Profile, error) {
	row, err := db.New(pool).GetUserAuthProfileByID(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return user.Profile{}, user.ErrNotFound
	}
	if err != nil {
		return user.Profile{}, err
	}
	return userProfileFromIDRow(row), nil
}
