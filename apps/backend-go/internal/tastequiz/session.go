package tastequiz

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
func GetSession(ctx context.Context, pool *pgxpool.Pool, guesserID, sessionID uuid.UUID) (SessionResponse, error) {
	const sq = `
SELECT id, guesser_user_id, owner_user_id, status, round_points, started_at, finished_at
FROM taste_quiz_session WHERE id = $1`
	var (
		resp SessionResponse
		fin  *time.Time
	)
	err := pool.QueryRow(ctx, sq, sessionID).Scan(
		&resp.ID, &resp.GuesserUserID, &resp.OwnerUserID, &resp.Status, &resp.RoundPoints, &resp.CreatedAt, &fin,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionResponse{}, ErrSessionNotFound
	}
	if err != nil {
		return SessionResponse{}, err
	}
	if resp.GuesserUserID != guesserID {
		return SessionResponse{}, ErrForbidden
	}
	resp.CompletedAt = fin

	rows, err := pool.Query(ctx, `
SELECT id, card_id, order_index, snapshot_title, snapshot_poster_url, snapshot_company, snapshot_mood_before,
       snapshot_owner_rating, snapshot_mood_after, snapshot_watch_note, guess_rating, points, verdict_key, answered_at
FROM taste_quiz_session_card
WHERE session_id = $1
ORDER BY order_index ASC`, sessionID)
	if err != nil {
		return SessionResponse{}, err
	}
	defer rows.Close()

	var cards []SessionCard
	for rows.Next() {
		var c SessionCard
		var ownerRating, guessRating, points sql.NullFloat64
		var moodAfter, watchNote, verdict *string
		var answeredAt *time.Time
		if err := rows.Scan(
			&c.SessionCardID, &c.CardID, &c.OrderIndex, &c.Title, &c.PosterURL, &c.Company, &c.MoodBefore,
			&ownerRating, &moodAfter, &watchNote, &guessRating, &points, &verdict, &answeredAt,
		); err != nil {
			return SessionResponse{}, err
		}
		if ownerRating.Valid {
			v := ownerRating.Float64
			c.OwnerRating = &v
		}
		if answeredAt != nil {
			c.MoodAfter = moodAfter
			c.WatchNote = watchNote
			if points.Valid {
				v := points.Float64
				c.RoundPoints = &v
			}
		}
		if guessRating.Valid {
			v := guessRating.Float64
			c.GuessRating = &v
		}
		c.VerdictKey = verdict
		c.AnsweredAt = answeredAt
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		return SessionResponse{}, err
	}
	if cards == nil {
		cards = []SessionCard{}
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
