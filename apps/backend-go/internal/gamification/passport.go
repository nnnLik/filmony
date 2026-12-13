package gamification

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
)

// Stamp matches PassportStampResponse.
type Stamp struct {
	StampID           string     `json:"stamp_id"`
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	Unlocked          bool       `json:"unlocked"`
	UnlockedAt        *time.Time `json:"unlocked_at"`
	ProgressCurrent   *int       `json:"progress_current"`
	ProgressTarget    *int       `json:"progress_target"`
	UnlockCardID      *int64     `json:"unlock_card_id"`
	UnlockFilmTitle   *string    `json:"unlock_film_title"`
	UnlockFilmPoster  *string    `json:"unlock_film_poster_url"`
}

// PassportResult is passport stamps for a user.
type PassportResult struct {
	Stamps        []Stamp `json:"stamps"`
	UnlockedCount int     `json:"unlocked_count"`
}

type unlockFilm struct {
	at     time.Time
	cardID int64
	title  string
	poster *string
}

// ComputePassportStamps mirrors ComputePassportStampsService.execute.
func ComputePassportStamps(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (PassportResult, error) {
	rows, err := pool.Query(ctx, `
SELECT uc.id, COALESCE(uc.completed_at, uc.created_at) AS completed_at,
       f.title, f.year, f.poster_url, f.countries, f.genres
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
ORDER BY COALESCE(uc.completed_at, uc.created_at) ASC, uc.id ASC`, userID)
	if err != nil {
		return PassportResult{}, err
	}
	defer rows.Close()

	decadeFirst := map[int]unlockFilm{}
	yearFirst := map[int]unlockFilm{}
	countries := map[string]struct{}{}
	genres := map[string]struct{}{}

	for rows.Next() {
		var cardID int64
		var completed time.Time
		var title string
		var year *int
		var poster *string
		var countryList, genreList filmjson.StringArray
		if err := rows.Scan(&cardID, &completed, &title, &year, &poster, &countryList, &genreList); err != nil {
			return PassportResult{}, err
		}
		completed = completed.UTC()
		for _, c := range countryList {
			n := strings.TrimSpace(strings.ToLower(c))
			if n != "" {
				countries[n] = struct{}{}
			}
		}
		for _, g := range genreList {
			n := strings.TrimSpace(strings.ToLower(g))
			if n != "" {
				genres[n] = struct{}{}
			}
		}
		if year != nil {
			decade := (*year / 10) * 10
			if decade >= 1960 && decade < 2030 {
				if _, ok := decadeFirst[decade]; !ok {
					decadeFirst[decade] = unlockFilm{at: completed, cardID: cardID, title: title, poster: poster}
				}
			}
		}
		calYear := completed.Year()
		if _, ok := yearFirst[calYear]; !ok {
			yearFirst[calYear] = unlockFilm{at: completed, cardID: cardID, title: title, poster: poster}
		}
	}
	if err := rows.Err(); err != nil {
		return PassportResult{}, err
	}

	var stamps []Stamp
	for _, decade := range PassportDecades {
		stampID := fmt.Sprintf("decade_first_%d", decade)
		unlock, ok := decadeFirst[decade]
		st := Stamp{
			StampID:     stampID,
			Title:       stampTitle(stampID, fmt.Sprintf("Десятилетие %d-е", decade)),
			Description: stampDescription(stampID, fmt.Sprintf("Первая оценка фильма %d-х годов", decade)),
			Unlocked:    ok,
		}
		if ok {
			st.UnlockedAt = timePtr(unlock.at)
			st.UnlockCardID = &unlock.cardID
			st.UnlockFilmTitle = &unlock.title
			st.UnlockFilmPoster = unlock.poster
		}
		stamps = append(stamps, st)
	}

	years := make([]int, 0, len(yearFirst))
	for y := range yearFirst {
		years = append(years, y)
	}
	sortInts(years)
	for _, calYear := range years {
		unlock := yearFirst[calYear]
		st := Stamp{
			StampID:          fmt.Sprintf("year_first_rated_%d", calYear),
			Title:            fmt.Sprintf("Первый просмотр %d", calYear),
			Description:      fmt.Sprintf("Первая оценка в %d году", calYear),
			Unlocked:         true,
			UnlockedAt:       timePtr(unlock.at),
			UnlockCardID:     &unlock.cardID,
			UnlockFilmTitle:  &unlock.title,
			UnlockFilmPoster: unlock.poster,
		}
		stamps = append(stamps, st)
	}

	totalCountries := len(countries)
	for _, milestone := range CountriesTotalMilestones {
		stampID := fmt.Sprintf("countries_total_%d", milestone)
		cur := totalCountries
		st := Stamp{
			StampID:         stampID,
			Title:           stampTitle(stampID, fmt.Sprintf("%d стран", milestone)),
			Description:     stampDescription(stampID, fmt.Sprintf("Оценил фильмы из %d разных стран", milestone)),
			Unlocked:        totalCountries >= milestone,
			ProgressCurrent: &cur,
			ProgressTarget:  &milestone,
		}
		stamps = append(stamps, st)
	}

	totalGenres := len(genres)
	for _, milestone := range GenresTotalMilestones {
		stampID := fmt.Sprintf("genres_total_%d", milestone)
		cur := totalGenres
		st := Stamp{
			StampID:         stampID,
			Title:           stampTitle(stampID, fmt.Sprintf("%d жанров", milestone)),
			Description:     stampDescription(stampID, fmt.Sprintf("Оценил фильмы из %d разных жанров", milestone)),
			Unlocked:        totalGenres >= milestone,
			ProgressCurrent: &cur,
			ProgressTarget:  &milestone,
		}
		stamps = append(stamps, st)
	}

	unlockedCount := 0
	for _, st := range stamps {
		if st.Unlocked {
			unlockedCount++
		}
	}
	return PassportResult{Stamps: stamps, UnlockedCount: unlockedCount}, nil
}

func timePtr(t time.Time) *time.Time {
	utc := t.UTC()
	return &utc
}

func sortInts(s []int) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}