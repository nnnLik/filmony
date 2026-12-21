package yearrecap

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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

func snapshotFromRow(row db.GetYearRecapSnapshotByUserAndYearRow) Snapshot {
	return Snapshot{
		UserID:         pgconv.FromUUID(row.UserID),
		Year:           int(row.Year),
		Payload:        json.RawMessage(row.Payload),
		PayloadVersion: int(row.PayloadVersion),
		IsFinal:        row.IsFinal,
		IsHidden:       row.IsHidden,
	}
}

func getByYear(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year int) (*Snapshot, error) {
	row, err := db.New(pool).GetYearRecapSnapshotByUserAndYear(ctx, db.GetYearRecapSnapshotByUserAndYearParams{
		UserID: pgconv.UUID(userID),
		Year:   int32(year),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s := snapshotFromRow(row)
	return &s, nil
}

func latest(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, visibleOnly bool) (*Snapshot, error) {
	q := db.New(pool)
	uid := pgconv.UUID(userID)
	if visibleOnly {
		row, err := q.GetLatestVisibleYearRecapSnapshotByUser(ctx, uid)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		s := Snapshot{
			UserID:         pgconv.FromUUID(row.UserID),
			Year:           int(row.Year),
			Payload:        json.RawMessage(row.Payload),
			PayloadVersion: int(row.PayloadVersion),
			IsFinal:        row.IsFinal,
			IsHidden:       row.IsHidden,
		}
		return &s, nil
	}
	row, err := q.GetLatestYearRecapSnapshotByUser(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s := Snapshot{
		UserID:         pgconv.FromUUID(row.UserID),
		Year:           int(row.Year),
		Payload:        json.RawMessage(row.Payload),
		PayloadVersion: int(row.PayloadVersion),
		IsFinal:        row.IsFinal,
		IsHidden:       row.IsHidden,
	}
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
	return db.New(pool).UpsertYearRecapSnapshotSeed(ctx, db.UpsertYearRecapSnapshotSeedParams{
		UserID:         pgconv.UUID(userID),
		Year:           int32(year),
		Payload:        []byte(payload),
		PayloadVersion: int32(PayloadVersion),
		ComputedAt:     pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		IsHidden:       hidden,
	})
}
