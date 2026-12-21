package franchises

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

var ErrFranchiseNotFound = errors.New("franchise not found")
var ErrInvalidCursor = errors.New("invalid cursor")

// Summary matches FranchiseSummaryResponse.
type Summary struct {
	FranchiseKey       string   `json:"franchise_key"`
	Label              string   `json:"label"`
	FilmsCount         int      `json:"films_count"`
	AvgCommunityRating *float64 `json:"avg_community_rating"`
}

// GetSummary matches GetFranchiseSummaryService.execute.
func GetSummary(ctx context.Context, pool *pgxpool.Pool, franchiseKey string) (Summary, error) {
	key := strings.TrimSpace(franchiseKey)
	if key == "" {
		return Summary{}, ErrFranchiseNotFound
	}

	label, err := ResolveLabel(ctx, pool, key)
	if err != nil {
		return Summary{}, err
	}

	stats, err := db.New(pool).GetFranchiseCommunityStats(ctx, pgtype.Text{String: key, Valid: true})
	if err != nil {
		return Summary{}, err
	}
	if stats.FilmsCount == 0 {
		return Summary{}, ErrFranchiseNotFound
	}

	avgRounded := math.Round(stats.AvgRating*10) / 10

	return Summary{
		FranchiseKey:       key,
		Label:              label,
		FilmsCount:         int(stats.FilmsCount),
		AvgCommunityRating: &avgRounded,
	}, nil
}
