package genres

import (
	"context"
	"errors"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/genreslug"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

var ErrGenreNotFound = errors.New("genre not found")

type Summary struct {
	Slug               string   `json:"slug"`
	Genre              string   `json:"genre"`
	FilmsCount         int      `json:"films_count"`
	AvgCommunityRating *float64 `json:"avg_community_rating"`
	TopGenres          []string `json:"top_genres"`
}

// GetSummary matches GetGenreSummaryService.
func GetSummary(ctx context.Context, pool *pgxpool.Pool, slug string) (Summary, error) {
	genreName, err := ResolveBySlug(ctx, pool, slug)
	if err != nil {
		return Summary{}, err
	}
	if genreName == "" {
		return Summary{}, ErrGenreNotFound
	}
	stats, err := db.New(pool).GetGenreCommunityStats(ctx, genreName)
	if err != nil {
		return Summary{}, err
	}
	if stats.FilmsCount == 0 {
		return Summary{}, ErrGenreNotFound
	}
	avgRounded := math.Round(stats.AvgRating*10) / 10
	return Summary{
		Slug:               genreslug.Slug(genreName),
		Genre:              genreName,
		FilmsCount:         int(stats.FilmsCount),
		AvgCommunityRating: &avgRounded,
		TopGenres:          []string{genreName},
	}, nil
}
