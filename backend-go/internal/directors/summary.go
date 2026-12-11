package directors

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/card"
)

var ErrDirectorNotFound = errors.New("director not found")

// Summary matches DirectorSummaryResponse.
type Summary struct {
	KinopoiskID          int      `json:"kinopoisk_id"`
	Name                 string   `json:"name"`
	PosterURL            *string  `json:"poster_url"`
	FilmsCount           int      `json:"films_count"`
	AvgCommunityRating   *float64 `json:"avg_community_rating"`
}

// GetSummary matches GetDirectorSummaryService.execute.
func GetSummary(ctx context.Context, pool *pgxpool.Pool, kinopoiskID int) (Summary, error) {
	var name *string
	err := pool.QueryRow(ctx, `
SELECT primary_director_name FROM film
WHERE primary_director_kinopoisk_id = $1 AND primary_director_name IS NOT NULL
LIMIT 1`, kinopoiskID).Scan(&name)
	if err != nil && err != pgx.ErrNoRows {
		return Summary{}, err
	}
	var poster *string
	_ = pool.QueryRow(ctx, `
SELECT primary_director_poster_url FROM film
WHERE primary_director_kinopoisk_id = $1 AND primary_director_poster_url IS NOT NULL
LIMIT 1`, kinopoiskID).Scan(&poster)

	if name == nil {
		var anyFilms int
		err := pool.QueryRow(ctx, `
SELECT COUNT(*)::int FROM film WHERE primary_director_kinopoisk_id = $1`, kinopoiskID).Scan(&anyFilms)
		if err != nil {
			return Summary{}, err
		}
		if anyFilms == 0 {
			return Summary{}, ErrDirectorNotFound
		}
	}

	displayName := fmt.Sprintf("Режиссёр #%d", kinopoiskID)
	if name != nil {
		if s := strings.TrimSpace(*name); s != "" {
			displayName = s
		}
	}

	var filmsCount int
	var avg *float64
	err = pool.QueryRow(ctx, `
SELECT COUNT(DISTINCT f.id)::int, AVG(uc.rating)
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE f.primary_director_kinopoisk_id = $1 AND `+card.RatedCardSQLSuffix, kinopoiskID).Scan(&filmsCount, &avg)
	if err != nil {
		return Summary{}, err
	}
	if filmsCount == 0 {
		return Summary{}, ErrDirectorNotFound
	}

	var avgRounded *float64
	if avg != nil {
		r := math.Round(*avg*10) / 10
		avgRounded = &r
	}

	var posterOut *string
	if poster != nil {
		if s := strings.TrimSpace(*poster); s != "" {
			posterOut = &s
		}
	}

	return Summary{
		KinopoiskID:        kinopoiskID,
		Name:               displayName,
		PosterURL:          posterOut,
		FilmsCount:         filmsCount,
		AvgCommunityRating: avgRounded,
	}, nil
}