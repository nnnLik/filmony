package yearrecap

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PayloadVersion matches Python PAYLOAD_VERSION.
const PayloadVersion = 4

// ErrNotFound when recap cannot be loaded or built.
var ErrNotFound = errors.New("year recap not found")

// Snapshot row from year_recap_snapshot.
type Snapshot struct {
	UserID         uuid.UUID
	Year           int
	Payload        json.RawMessage
	PayloadVersion int
	IsFinal        bool
	IsHidden       bool
}

// Response mirrors YearRecapResponse.
type Response struct {
	Year     int             `json:"year"`
	IsFinal  bool            `json:"is_final"`
	IsHidden bool            `json:"is_hidden"`
	Payload  json.RawMessage `json:"payload"`
}

func toResponse(s Snapshot) Response {
	return Response{
		Year:     s.Year,
		IsFinal:  s.IsFinal,
		IsHidden: s.IsHidden,
		Payload:  s.Payload,
	}
}

func getByYear(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year int) (*Snapshot, error) {
	const q = `
SELECT user_id, year, payload, payload_version, is_final, is_hidden
FROM year_recap_snapshot
WHERE user_id = $1 AND year = $2`
	var s Snapshot
	var payload []byte
	err := pool.QueryRow(ctx, q, userID, year).Scan(
		&s.UserID, &s.Year, &payload, &s.PayloadVersion, &s.IsFinal, &s.IsHidden,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.Payload = json.RawMessage(payload)
	return &s, nil
}

func latest(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, visibleOnly bool) (*Snapshot, error) {
	q := `
SELECT user_id, year, payload, payload_version, is_final, is_hidden
FROM year_recap_snapshot
WHERE user_id = $1`
	if visibleOnly {
		q += ` AND is_hidden = false`
	}
	q += ` ORDER BY year DESC LIMIT 1`
	var s Snapshot
	var payload []byte
	err := pool.QueryRow(ctx, q, userID).Scan(
		&s.UserID, &s.Year, &payload, &s.PayloadVersion, &s.IsFinal, &s.IsHidden,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.Payload = json.RawMessage(payload)
	return &s, nil
}

// BannerItem mirrors YearRecapBannerResponse.
type BannerItem struct {
	Year           int      `json:"year"`
	ArchetypeTitle string   `json:"archetype_title"`
	TopFilmTitle   *string  `json:"top_film_title"`
	TopFilmRating  *float64 `json:"top_film_rating"`
	IsFinal        bool     `json:"is_final"`
}

type BannerListResponse struct {
	Items []BannerItem `json:"items"`
}

func bannerFromSnapshot(s Snapshot) BannerItem {
	var payload map[string]any
	_ = json.Unmarshal(s.Payload, &payload)
	archetypeTitle := ""
	if arch, ok := payload["archetype"].(map[string]any); ok {
		if t, ok := arch["title"].(string); ok {
			archetypeTitle = t
		}
	}
	var topTitle *string
	var topRating *float64
	if top, ok := payload["top"].(map[string]any); ok {
		if films, ok := top["top_films_year"].([]any); ok && len(films) > 0 {
			if first, ok := films[0].(map[string]any); ok {
				if t, ok := first["title"].(string); ok {
					topTitle = &t
				}
				if r, ok := first["rating"].(float64); ok {
					topRating = &r
				}
			}
		}
	}
	return BannerItem{
		Year:           s.Year,
		ArchetypeTitle: archetypeTitle,
		TopFilmTitle:   topTitle,
		TopFilmRating:  topRating,
		IsFinal:        s.IsFinal,
	}
}

// SeedSnapshot inserts a snapshot (integration tests).
func SeedSnapshot(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year int, payload json.RawMessage, hidden bool) error {
	const q = `
INSERT INTO year_recap_snapshot (user_id, year, payload, payload_version, computed_at, is_final, is_hidden, library_listed_at)
VALUES ($1, $2, $3, $4, $5, false, $6, $5)
ON CONFLICT (user_id, year) DO UPDATE SET payload = EXCLUDED.payload, is_hidden = EXCLUDED.is_hidden`
	_, err := pool.Exec(ctx, q, userID, year, payload, PayloadVersion, time.Now().UTC(), hidden)
	return err
}
