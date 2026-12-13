package tastequiz

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInviteNotFound when token is invalid.
var ErrInviteNotFound = errors.New("invite not found")

// InviteOwnerSnippet mirrors TasteQuizInviteOwnerSnippetResponse.
type InviteOwnerSnippet struct {
	UserID      uuid.UUID `json:"user_id"`
	ProfileSlug string    `json:"profile_slug"`
	DisplayName *string   `json:"display_name"`
	AvatarURL   *string   `json:"avatar_url"`
}

// ResolveInviteResponse mirrors TasteQuizResolveInviteResponse.
type ResolveInviteResponse struct {
	Owner              InviteOwnerSnippet `json:"owner"`
	InviteToken        string             `json:"invite_token"`
	ShareURL           *string            `json:"share_url"`
	CanPlay            bool               `json:"can_play"`
	Reason             *string            `json:"reason"`
	OwnerRatedCount    int                `json:"owner_rated_count"`
	GateMinRatedCards  int                `json:"gate_min_rated_cards"`
	Expired            bool               `json:"expired"`
}

// ResolveInvite loads invite metadata for deep links.
func ResolveInvite(ctx context.Context, pool *pgxpool.Pool, token string, guesserID *uuid.UUID) (ResolveInviteResponse, error) {
	token = trim(token)
	const q = `
SELECT owner_user_id, expires_at FROM taste_quiz_invite WHERE token = $1`
	var ownerID uuid.UUID
	var expiresAt time.Time
	err := pool.QueryRow(ctx, q, token).Scan(&ownerID, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ResolveInviteResponse{}, ErrInviteNotFound
	}
	if err != nil {
		return ResolveInviteResponse{}, err
	}
	now := time.Now().UTC()
	expired := !expiresAt.After(now)

	var slug string
	var display, photo *string
	err = pool.QueryRow(ctx, `
SELECT profile_slug, display_name, photo_url FROM "user" WHERE id = $1`, ownerID).
		Scan(&slug, &display, &photo)
	if errors.Is(err, pgx.ErrNoRows) {
		return ResolveInviteResponse{}, ErrInviteNotFound
	}
	if err != nil {
		return ResolveInviteResponse{}, err
	}
	ownerRated, err := countMeaningfulRatedCards(ctx, pool, ownerID)
	if err != nil {
		return ResolveInviteResponse{}, err
	}
	canPlay := ownerRated >= gateMinRatedCards && !expired
	var reason *string
	if expired {
		reason = strPtr("invite_expired")
		canPlay = false
	} else if ownerRated < gateMinRatedCards {
		reason = strPtr("owner_insufficient_cards")
		canPlay = false
	} else if guesserID != nil {
		if *guesserID == ownerID {
			canPlay = false
			reason = strPtr("cannot_play_self")
		} else {
			check, err := CheckCanPlay(ctx, pool, *guesserID, ownerID, &token)
			if err != nil {
				return ResolveInviteResponse{}, err
			}
			if !check.CanPlay {
				canPlay = false
				reason = check.Reason
			} else if check.ActiveSessionID != nil {
				canPlay = false
				reason = strPtr("active_session_exists")
			}
		}
	}
	share := buildTasteQuizShareURL(token)
	return ResolveInviteResponse{
		Owner: InviteOwnerSnippet{
			UserID: ownerID, ProfileSlug: slug, DisplayName: display, AvatarURL: photo,
		},
		InviteToken:       token,
		ShareURL:          share,
		CanPlay:           canPlay,
		Reason:            reason,
		OwnerRatedCount:   ownerRated,
		GateMinRatedCards: gateMinRatedCards,
		Expired:           expired,
	}, nil
}

func buildTasteQuizShareURL(token string) *string {
	// Mini app URL requires TELEGRAM_BOT_TOKEN configuration; return nil in Go parity when unset.
	_ = token
	return nil
}