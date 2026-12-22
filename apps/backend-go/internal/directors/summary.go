package directors

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

var ErrDirectorNotFound = errors.New("director not found")

// Summary matches DirectorSummaryResponse.
type Summary struct {
	KinopoiskID        int      `json:"kinopoisk_id"`
	Name               string   `json:"name"`
	PosterURL          *string  `json:"poster_url"`
	FilmsCount         int      `json:"films_count"`
	AvgCommunityRating *float64 `json:"avg_community_rating"`
}

// GetSummary matches GetDirectorSummaryService.execute.
func GetSummary(ctx context.Context, pool *pgxpool.Pool, kinopoiskID int) (Summary, error) {
	queries := db.New(pool)
	kp32, err := safeint.Int32FromInt(kinopoiskID)
	if err != nil {
		return Summary{}, err
	}
	kp := pgtype.Int4{Int32: kp32, Valid: true}

	nameRow, err := queries.GetDirectorNameByKinopoiskID(ctx, kp)
	var name *string
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Summary{}, err
	}
	if err == nil && nameRow.Valid {
		s := nameRow.String
		name = &s
	}

	posterRow, err := queries.GetDirectorPosterByKinopoiskID(ctx, kp)
	var poster *string
	if err == nil && posterRow.Valid {
		s := posterRow.String
		poster = &s
	}

	if name == nil {
		anyFilms, err := queries.CountFilmsByDirectorKinopoiskID(ctx, kp)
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

	stats, err := queries.GetDirectorCommunityStats(ctx, kp)
	if err != nil {
		return Summary{}, err
	}
	if stats.FilmsCount == 0 {
		return Summary{}, ErrDirectorNotFound
	}

	avgRounded := math.Round(stats.AvgRating*10) / 10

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
		FilmsCount:         int(stats.FilmsCount),
		AvgCommunityRating: &avgRounded,
	}, nil
}
