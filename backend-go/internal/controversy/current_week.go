package controversy

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Item is the API controversy payload (subset of full compute result).
type Item struct {
	AnchorFilmID         *int     `json:"anchor_film_id"`
	AnchorCatalogItemID  *int     `json:"anchor_catalog_item_id"`
	Title                string   `json:"title"`
	Spread               float64  `json:"spread"`
	RaterCount           int      `json:"rater_count"`
	MinRating            float64  `json:"min_rating"`
	MaxRating            float64  `json:"max_rating"`
}

// CurrentWeekResponse matches WeeklyControversyResponse.
type CurrentWeekResponse struct {
	WeekStart    string `json:"week_start"`
	Controversy  *Item  `json:"controversy"`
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
	const q = `
SELECT anchor_film_id, anchor_catalog_item_id, title, spread, rater_count, min_rating, max_rating
FROM weekly_controversy_state
WHERE user_id = $1 AND week_start = $2 AND title IS NOT NULL AND spread IS NOT NULL`
	var item Item
	var title *string
	var spread *float64
	err := pool.QueryRow(ctx, q, userID, weekStart).Scan(
		&item.AnchorFilmID, &item.AnchorCatalogItemID, &title, &spread,
		&item.RaterCount, &item.MinRating, &item.MaxRating,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if title == nil || spread == nil {
		return nil, nil
	}
	item.Title = *title
	item.Spread = *spread
	return &item, nil
}

// computePrimary is a placeholder until full ComputeWeeklyControversyService port (TDD: extend tests).
func computePrimary(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, now time.Time) (*Item, error) {
	var n int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_subscription WHERE follower_user_id = $1`, viewerID).Scan(&n)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	_ = now
	// TODO: port ComputeWeeklyControversyService (see test_weekly_controversy_routes.py)
	return nil, nil
}