package tastequiz

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

const gateMinRatedCards = 10

// ErrOwnerNotFound when owner user is missing.
var ErrOwnerNotFound = errors.New("owner not found")

// ErrSelfPlay when guesser equals owner.
var ErrSelfPlay = errors.New("cannot play against yourself")

// CanPlayResponse mirrors TasteQuizCanPlayResponse.
type CanPlayResponse struct {
	CanPlay             bool       `json:"can_play"`
	Reason              *string    `json:"reason"`
	OwnerRatedCount     int        `json:"owner_rated_count"`
	RequiresFollow      bool       `json:"requires_follow"`
	GuesserFollowsOwner bool       `json:"guesser_follows_owner"`
	ActiveSessionID     *uuid.UUID `json:"active_session_id"`
	GateMinRatedCards   int        `json:"gate_min_rated_cards"`
}

func countMeaningfulRatedCards(ctx context.Context, queries *db.Queries, ownerID uuid.UUID) (int, error) {
	n, err := queries.CountMeaningfulRatedCardsByUser(ctx, pgUUID(ownerID))
	return int(n), err
}

func validInvite(ctx context.Context, queries *db.Queries, ownerID uuid.UUID, token string) (bool, error) {
	token = trim(token)
	if token == "" {
		return false, nil
	}
	_, err := queries.TasteQuizInviteValid(ctx, db.TasteQuizInviteValidParams{
		Token:       token,
		OwnerUserID: pgUUID(ownerID),
		ExpiresAt:   pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func guesserFollowsOwner(ctx context.Context, queries *db.Queries, guesserID, ownerID uuid.UUID) (bool, error) {
	_, err := queries.GuesserFollowsOwnerExists(ctx, db.GuesserFollowsOwnerExistsParams{
		FollowerUserID:  pgUUID(guesserID),
		FollowingUserID: pgUUID(ownerID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func activeSessionID(ctx context.Context, queries *db.Queries, guesserID, ownerID uuid.UUID) (*uuid.UUID, error) {
	id, err := queries.GetActiveTasteQuizSessionID(ctx, db.GetActiveTasteQuizSessionIDParams{
		GuesserUserID: pgUUID(guesserID),
		OwnerUserID:   pgUUID(ownerID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := fromPgUUID(id)
	return &out, nil
}

// CheckCanPlay evaluates whether a guesser can start a quiz.
func CheckCanPlay(ctx context.Context, queries *db.Queries, guesserID, ownerID uuid.UUID, inviteToken *string) (CanPlayResponse, error) {
	if guesserID == ownerID {
		return CanPlayResponse{}, ErrSelfPlay
	}
	_, err := queries.UserExistsByID(ctx, pgUUID(ownerID))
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
	ownerRated, err := countMeaningfulRatedCards(ctx, queries, ownerID)
	if err != nil {
		return CanPlayResponse{}, err
	}
	inviteValid, err := validInvite(ctx, queries, ownerID, token)
	if err != nil {
		return CanPlayResponse{}, err
	}
	requiresFollow := !inviteValid
	follows, err := guesserFollowsOwner(ctx, queries, guesserID, ownerID)
	if err != nil {
		return CanPlayResponse{}, err
	}
	active, err := activeSessionID(ctx, queries, guesserID, ownerID)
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
