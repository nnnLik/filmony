package tastequiz

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// ErrSessionNotFound when quiz session is missing.
var ErrSessionNotFound = errors.New("session not found")

// ErrForbidden when viewer is not the guesser.
var ErrForbidden = errors.New("forbidden")

// SessionCard mirrors TasteQuizSessionCardResponse.
type SessionCard struct {
	SessionCardID uuid.UUID  `json:"session_card_id"`
	CardID        int        `json:"card_id"`
	OrderIndex    int        `json:"order_index"`
	Title         string     `json:"title"`
	PosterURL     *string    `json:"poster_url"`
	Company       string     `json:"company"`
	MoodBefore    string     `json:"mood_before"`
	OwnerRating   *float64   `json:"owner_rating"`
	MoodAfter     *string    `json:"mood_after"`
	WatchNote     *string    `json:"watch_note"`
	GuessRating   *float64   `json:"guess_rating"`
	RoundPoints   *float64   `json:"round_points"`
	VerdictKey    *string    `json:"verdict_key"`
	AnsweredAt    *time.Time `json:"answered_at"`
}

// SessionResponse mirrors TasteQuizSessionResponse.
type SessionResponse struct {
	ID            uuid.UUID     `json:"id"`
	GuesserUserID uuid.UUID     `json:"guesser_user_id"`
	OwnerUserID   uuid.UUID     `json:"owner_user_id"`
	Status        string        `json:"status"`
	CardCount     int           `json:"card_count"`
	CurrentIndex  int           `json:"current_index"`
	RoundPoints   float64       `json:"round_points"`
	Cards         []SessionCard `json:"cards"`
	CreatedAt     time.Time     `json:"created_at"`
	CompletedAt   *time.Time    `json:"completed_at"`
}

// GetSession loads a session for the guesser.
func GetSession(ctx context.Context, queries *db.Queries, guesserID, sessionID uuid.UUID) (SessionResponse, error) {
	row, err := queries.GetTasteQuizSessionByID(ctx, pgUUID(sessionID))
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionResponse{}, ErrSessionNotFound
	}
	if err != nil {
		return SessionResponse{}, err
	}
	resp := SessionResponse{
		ID:            fromPgUUID(row.ID),
		GuesserUserID: fromPgUUID(row.GuesserUserID),
		OwnerUserID:   fromPgUUID(row.OwnerUserID),
		Status:        row.Status,
		RoundPoints:   row.RoundPoints,
		CreatedAt:     row.StartedAt.Time,
		CompletedAt:   timestamptzPtr(row.FinishedAt),
	}
	if resp.GuesserUserID != guesserID {
		return SessionResponse{}, ErrForbidden
	}

	cardRows, err := queries.ListTasteQuizSessionCardsBySessionID(ctx, pgUUID(sessionID))
	if err != nil {
		return SessionResponse{}, err
	}
	cards := make([]SessionCard, 0, len(cardRows))
	for _, r := range cardRows {
		ownerRating := r.SnapshotOwnerRating
		answeredAt := timestamptzPtr(r.AnsweredAt)
		c := SessionCard{
			SessionCardID: fromPgUUID(r.ID),
			CardID:        int(r.CardID),
			OrderIndex:    int(r.OrderIndex),
			Title:         r.SnapshotTitle,
			PosterURL:     textPtr(r.SnapshotPosterUrl),
			Company:       r.SnapshotCompany,
			MoodBefore:    r.SnapshotMoodBefore,
			OwnerRating:   &ownerRating,
			GuessRating:   float8Ptr(r.GuessRating),
			VerdictKey:    textPtr(r.VerdictKey),
			AnsweredAt:    answeredAt,
		}
		if answeredAt != nil {
			moodAfter := r.SnapshotMoodAfter
			watchNote := r.SnapshotWatchNote
			c.MoodAfter = &moodAfter
			c.WatchNote = &watchNote
			c.RoundPoints = float8Ptr(r.Points)
		}
		cards = append(cards, c)
	}
	current := len(cards)
	for _, c := range cards {
		if c.AnsweredAt == nil {
			current = c.OrderIndex
			break
		}
	}
	resp.Cards = cards
	resp.CardCount = len(cards)
	resp.CurrentIndex = current
	return resp, nil
}
