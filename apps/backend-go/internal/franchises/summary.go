package franchises

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/card"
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

	var filmsCount int
	var avg *float64
	err = pool.QueryRow(ctx, `
SELECT COUNT(DISTINCT f.id)::int, AVG(uc.rating)
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE f.franchise_key = $1 AND `+card.RatedCardSQLSuffix, key).Scan(&filmsCount, &avg)
	if err != nil {
		return Summary{}, err
	}
	if filmsCount == 0 {
		return Summary{}, ErrFranchiseNotFound
	}

	var avgRounded *float64
	if avg != nil {
		r := math.Round(*avg*10) / 10
		avgRounded = &r
	}

	return Summary{
		FranchiseKey:       key,
		Label:              label,
		FilmsCount:         filmsCount,
		AvgCommunityRating: avgRounded,
	}, nil
}
