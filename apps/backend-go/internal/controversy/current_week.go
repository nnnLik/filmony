package controversy

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// Item is the API controversy payload (subset of full compute result).
type Item struct {
	AnchorFilmID        *int    `json:"anchor_film_id"`
	AnchorCatalogItemID *int    `json:"anchor_catalog_item_id"`
	Title               string  `json:"title"`
	Spread              float64 `json:"spread"`
	RaterCount          int     `json:"rater_count"`
	MinRating           float64 `json:"min_rating"`
	MaxRating           float64 `json:"max_rating"`
}

// CurrentWeekResponse matches WeeklyControversyResponse.
type CurrentWeekResponse struct {
	WeekStart   string `json:"week_start"`
	Controversy *Item  `json:"controversy"`
}

// GetCurrentWeek matches GetCurrentWeekControversyService for read path + empty circle.
func GetCurrentWeek(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, now time.Time) (CurrentWeekResponse, error) {
	weekStart := weekStartForTime(now.UTC())
	resp := CurrentWeekResponse{WeekStart: weekStart.Format("2006-01-02")}

	stored, err := loadState(ctx, pool, viewerID, weekStart)
	if err != nil {
		return resp, err
	}
	if stored != nil {
		resp.Controversy = stored
		return resp, nil
	}

	// No persisted row — compute path (ported incrementally; nil when circle cannot yield controversy).
	computed, err := computePrimary(ctx, pool, viewerID, now.UTC())
	if err != nil {
		return resp, err
	}
	resp.Controversy = computed
	return resp, nil
}

func weekStartForTime(t time.Time) time.Time {
	utc := t.UTC()
	day := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
	offset := int(day.Weekday()) - int(time.Monday)
	if offset < 0 {
		offset += 7
	}
	return day.AddDate(0, 0, -offset)
}

func loadState(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, weekStart time.Time) (*Item, error) {
	row, err := db.New(pool).GetWeeklyControversyState(ctx, db.GetWeeklyControversyStateParams{
		UserID:    pgconv.UUID(userID),
		WeekStart: pgtype.Date{Time: weekStart, Valid: true},
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var item Item
	item.AnchorFilmID = pgconv.Int4Ptr(row.AnchorFilmID)
	item.AnchorCatalogItemID = pgconv.Int4Ptr(row.AnchorCatalogItemID)
	if !row.Title.Valid || !row.Spread.Valid {
		return nil, nil
	}
	item.Title = row.Title.String
	item.Spread = row.Spread.Float64
	if row.RaterCount.Valid {
		item.RaterCount = int(row.RaterCount.Int32)
	}
	if row.MinRating.Valid {
		item.MinRating = row.MinRating.Float64
	}
	if row.MaxRating.Valid {
		item.MaxRating = row.MaxRating.Float64
	}
	return &item, nil
}

func computePrimary(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, now time.Time) (*Item, error) {
	primary, err := ComputeWeeklyBundle(ctx, pool, viewerID, now.UTC())
	if err != nil {
		return nil, err
	}
	if primary == nil || primary.Spread < MinSpreadForTelegramDigest {
		return nil, nil
	}
	var catalogID *int
	item := &Item{
		AnchorFilmID: primary.AnchorFilmID,
		Title:        primary.Title,
		Spread:       primary.Spread,
		RaterCount:   minRaterCount,
	}
	_ = catalogID
	return item, nil
}
