package tastequiz

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const gateMinRatedCards = 10

// ErrOwnerNotFound when owner user is missing.
var ErrOwnerNotFound = errors.New("owner not found")

// ErrSelfPlay when guesser equals owner.
var ErrSelfPlay = errors.New("cannot play against yourself")

// CanPlayResponse mirrors TasteQuizCanPlayResponse.
type CanPlayResponse struct {
	CanPlay              bool       `json:"can_play"`
	Reason               *string    `json:"reason"`
	OwnerRatedCount      int        `json:"owner_rated_count"`
	RequiresFollow       bool       `json:"requires_follow"`
	GuesserFollowsOwner  bool       `json:"guesser_follows_owner"`
	ActiveSessionID      *uuid.UUID `json:"active_session_id"`
	GateMinRatedCards    int        `json:"gate_min_rated_cards"`
}

func countMeaningfulRatedCards(ctx context.Context, pool *pgxpool.Pool, ownerID uuid.UUID) (int, error) {
	const q = `
SELECT COUNT(*) FROM user_card
WHERE user_id = $1 AND is_planned = false AND rating >= 1`
	var n int
	return n, pool.QueryRow(ctx, q, ownerID).Scan(&n)
}

func validInvite(ctx context.Context, pool *pgxpool.Pool, ownerID uuid.UUID, token string) (bool, error) {
	token = trim(token)
	if token == "" {
		return false, nil
	}
	const q = `
SELECT 1 FROM taste_quiz_invite
WHERE token = $1 AND owner_user_id = $2 AND expires_at > $3`
	var one int
	err := pool.QueryRow(ctx, q, token, ownerID, time.Now().UTC()).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func guesserFollowsOwner(ctx context.Context, pool *pgxpool.Pool, guesserID, ownerID uuid.UUID) (bool, error) {
	// Mirrors Python CheckTasteQuizCanPlayService._guesser_follows_owner (owner existence check).
	var one int
	err := pool.QueryRow(ctx, `SELECT 1 FROM "user" WHERE id = $1`, ownerID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func activeSessionID(ctx context.Context, pool *pgxpool.Pool, guesserID, ownerID uuid.UUID) (*uuid.UUID, error) {
	const q = `
SELECT id FROM taste_quiz_session
WHERE guesser_user_id = $1 AND owner_user_id = $2 AND status = 'active'`
	var id uuid.UUID
	err := pool.QueryRow(ctx, q, guesserID, ownerID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// CheckCanPlay evaluates whether a guesser can start a quiz.
func CheckCanPlay(ctx context.Context, pool *pgxpool.Pool, guesserID, ownerID uuid.UUID, inviteToken *string) (CanPlayResponse, error) {
	if guesserID == ownerID {
		return CanPlayResponse{}, ErrSelfPlay
	}
	var ownerExists int
	err := pool.QueryRow(ctx, `SELECT 1 FROM "user" WHERE id = $1`, ownerID).Scan(&ownerExists)
	if errors.Is(err, pgx.ErrNoRows) {
		return CanPlayResponse{}, ErrOwnerNotFound
	}
	if err != nil {
		return CanPlayResponse{}, err
	}
	token := ""
	if inviteToken != nil {
		token = *inviteToken
	}
	ownerRated, err := countMeaningfulRatedCards(ctx, pool, ownerID)
	if err != nil {
		return CanPlayResponse{}, err
	}
	inviteValid, err := validInvite(ctx, pool, ownerID, token)
	if err != nil {
		return CanPlayResponse{}, err
	}
	requiresFollow := !inviteValid
	follows, err := guesserFollowsOwner(ctx, pool, guesserID, ownerID)
	if err != nil {
		return CanPlayResponse{}, err
	}
	active, err := activeSessionID(ctx, pool, guesserID, ownerID)
	if err != nil {
		return CanPlayResponse{}, err
	}
	canPlay := true
	var reason *string
	if ownerRated < gateMinRatedCards {
		canPlay = false
		reason = strPtr("owner_insufficient_cards")
	} else if requiresFollow && !follows {
		canPlay = false
		reason = strPtr("not_following")
	} else if active != nil {
		canPlay = false
		reason = strPtr("active_session_exists")
	}
	return CanPlayResponse{
		CanPlay:             canPlay,
		Reason:              reason,
		OwnerRatedCount:     ownerRated,
		RequiresFollow:      requiresFollow,
		GuesserFollowsOwner: follows,
		ActiveSessionID:     active,
		GateMinRatedCards:   gateMinRatedCards,
	}, nil
}

func strPtr(s string) *string { return &s }

func trim(s string) string {
	i, j := 0, len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t') {
		j--
	}
	return s[i:j]
}