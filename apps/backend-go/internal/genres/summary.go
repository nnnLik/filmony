package genres

import (
	"context"
	"errors"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/genreslug"
)

var ErrGenreNotFound = errors.New("genre not found")

type Summary struct {
	Slug                 string   `json:"slug"`
	Genre                string   `json:"genre"`
	FilmsCount           int      `json:"films_count"`
	AvgCommunityRating   *float64 `json:"avg_community_rating"`
	TopGenres            []string `json:"top_genres"`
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
	const q = `
SELECT COUNT(DISTINCT f.id), AVG(uc.rating)
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE f.genres::jsonb @> to_jsonb(ARRAY[$1::text])
  AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL`
	var filmsCount int64
	var avg *float64
	err = pool.QueryRow(ctx, q, genreName).Scan(&filmsCount, &avg)
	if err != nil {
		return Summary{}, err
	}
	if filmsCount == 0 {
		return Summary{}, ErrGenreNotFound
	}
	var avgRounded *float64
	if avg != nil {
		r := math.Round(*avg*10) / 10
		avgRounded = &r
	}
	return Summary{
		Slug:               genreslug.Slug(genreName),
		Genre:              genreName,
		FilmsCount:         int(filmsCount),
		AvgCommunityRating: avgRounded,
		TopGenres:          []string{genreName},
	}, nil
}