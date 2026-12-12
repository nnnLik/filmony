package controversy

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DigestInsight is the weekly personal digest controversy block.
type DigestInsight struct {
	FilmTitle     string
	FriendDisplay string
	Spread        float64
	AnchorFilmID  *int64
}

// ControversyInsightForDigest computes controversy for weekly digest JSON at window end.
func ControversyInsightForDigest(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, windowEnd time.Time) (*DigestInsight, error) {
	now := windowEnd.UTC().Add(-time.Second)
	primary, err := ComputeWeeklyBundle(ctx, pool, userID, now)
	if err != nil || primary == nil {
		return nil, err
	}
	if primary.Spread < MinSpreadForTelegramDigest {
		return nil, nil
	}
	friendDisplay := "другом"
	if primary.PolarLowDisplay != "" {
		friendDisplay = primary.PolarLowDisplay
	} else if primary.PolarHighDisplay != "" {
		friendDisplay = primary.PolarHighDisplay
	}
	var anchorFilmID *int64
	if primary.AnchorFilmID != nil {
		v := int64(*primary.AnchorFilmID)
		anchorFilmID = &v
	}
	return &DigestInsight{
		FilmTitle:     primary.Title,
		FriendDisplay: friendDisplay,
		Spread:        primary.Spread,
		AnchorFilmID:  anchorFilmID,
	}, nil
}
