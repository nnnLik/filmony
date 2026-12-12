package achievements

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/cardstats"
)

const bingeDayMinRatings = 3

var horrorMarkers = map[string]struct{}{
	"ужасы": {}, "horror": {},
}

// Metrics holds per-user achievement progress inputs.
type Metrics struct {
	RatedCount        int
	CountriesCount    int
	GenresCount       int
	DecadesCount      int
	BingeDaysCount    int
	HorrorCount       int
	ContrarianCount   int
	DirectorMarathon  MarathonContext
	FranchiseMarathon MarathonContext
}

func (m Metrics) valueFor(metric string) int {
	switch metric {
	case "rated_count":
		return m.RatedCount
	case "countries_count":
		return m.CountriesCount
	case "genres_count":
		return m.GenresCount
	case "decades_count":
		return m.DecadesCount
	case "binge_days_count":
		return m.BingeDaysCount
	case "horror_count":
		return m.HorrorCount
	case "contrarian_count":
		return m.ContrarianCount
	case "director_marathon_count":
		return m.DirectorMarathon.Count
	case "franchise_marathon_count":
		return m.FranchiseMarathon.Count
	default:
		return 0
	}
}

// ComputeMetrics aggregates achievement metrics for one user.
func ComputeMetrics(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (Metrics, error) {
	rows, err := pool.Query(ctx, `
SELECT uc.id, uc.rating, uc.completed_at, uc.created_at,
       f.year, f.genres, f.countries, f.primary_director_kinopoisk_id, f.primary_director_name, f.franchise_key
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1 AND uc.film_id IS NOT NULL`, userID)
	if err != nil {
		return Metrics{}, err
	}
	defer rows.Close()

	type ratedRow struct {
		id           int64
		rating       float64
		completed    *time.Time
		created      time.Time
		year         *int
		genres       []string
		countries    []string
		director     *int
		directorName *string
		franchise    *string
	}

	var cards []ratedRow
	for rows.Next() {
		var r ratedRow
		if err := rows.Scan(&r.id, &r.rating, &r.completed, &r.created, &r.year, &r.genres, &r.countries, &r.director, &r.directorName, &r.franchise); err != nil {
			return Metrics{}, err
		}
		cards = append(cards, r)
	}
	if err := rows.Err(); err != nil {
		return Metrics{}, err
	}

	countries := map[string]struct{}{}
	genres := map[string]struct{}{}
	decades := map[int]struct{}{}
	horrorCount := 0
	byDay := map[string]int{}
	directorGroups := map[int]struct {
		name  string
		count int
	}{}
	franchiseGroups := map[string]int{}

	for _, row := range cards {
		for _, c := range row.countries {
			n := strings.TrimSpace(strings.ToLower(c))
			if n != "" {
				countries[n] = struct{}{}
			}
		}
		filmGenres := make([]string, 0, len(row.genres))
		for _, g := range row.genres {
			n := strings.TrimSpace(g)
			if n != "" {
				filmGenres = append(filmGenres, n)
				genres[strings.ToLower(n)] = struct{}{}
			}
		}
		if isHorror(filmGenres) {
			horrorCount++
		}
		if row.year != nil && *row.year > 0 {
			decades[(*row.year/10)*10] = struct{}{}
		}
		completed := row.created
		if row.completed != nil {
			completed = *row.completed
		}
		day := completed.UTC().Format("2006-01-02")
		byDay[day]++
		if row.director != nil {
			g := directorGroups[*row.director]
			if row.directorName != nil && strings.TrimSpace(*row.directorName) != "" {
				g.name = strings.TrimSpace(*row.directorName)
			}
			g.count++
			directorGroups[*row.director] = g
		}
		if row.franchise != nil && strings.TrimSpace(*row.franchise) != "" {
			franchiseGroups[strings.TrimSpace(*row.franchise)]++
		}
	}

	binge := 0
	for _, n := range byDay {
		if n >= bingeDayMinRatings {
			binge++
		}
	}

	contrarian, err := countContrarian(ctx, pool, userID)
	if err != nil {
		return Metrics{}, err
	}

	dirMarathon := bestDirectorMarathon(directorGroups)
	frMarathon := bestFranchiseMarathon(franchiseGroups)

	return Metrics{
		RatedCount:        len(cards),
		CountriesCount:    len(countries),
		GenresCount:       len(genres),
		DecadesCount:      len(decades),
		BingeDaysCount:    binge,
		HorrorCount:       horrorCount,
		ContrarianCount:   contrarian,
		DirectorMarathon:  dirMarathon,
		FranchiseMarathon: frMarathon,
	}, nil
}

func bestDirectorMarathon(groups map[int]struct {
	name  string
	count int
}) MarathonContext {
	bestID := 0
	best := 0
	bestName := ""
	for id, g := range groups {
		if g.count > best {
			best = g.count
			bestID = id
			bestName = g.name
		}
	}
	if best == 0 {
		return MarathonContext{}
	}
	ctx := map[string]any{"director_kinopoisk_id": bestID}
	if bestName != "" {
		ctx["director_name"] = bestName
	}
	return MarathonContext{Count: best, Context: ctx}
}

func bestFranchiseMarathon(groups map[string]int) MarathonContext {
	bestKey := ""
	best := 0
	for key, n := range groups {
		if n > best {
			best = n
			bestKey = key
		}
	}
	if best == 0 {
		return MarathonContext{}
	}
	return MarathonContext{
		Count:   best,
		Context: map[string]any{"franchise_key": bestKey},
	}
}

func isHorror(genres []string) bool {
	for _, g := range genres {
		if _, ok := horrorMarkers[strings.ToLower(strings.TrimSpace(g))]; ok {
			return true
		}
	}
	return false
}

func countContrarian(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (int, error) {
	rows, err := pool.Query(ctx, `
SELECT film_id, rating FROM user_card
WHERE user_id = $1 AND is_planned = false AND rating >= 1 AND film_id IS NOT NULL`, userID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type pair struct {
		filmID int
		rating float64
	}
	var userRatings []pair
	filmSet := map[int]struct{}{}
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.filmID, &p.rating); err != nil {
			return 0, err
		}
		userRatings = append(userRatings, p)
		filmSet[p.filmID] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(userRatings) == 0 {
		return 0, nil
	}
	filmIDs := make([]int, 0, len(filmSet))
	for id := range filmSet {
		filmIDs = append(filmIDs, id)
	}
	statRows, err := pool.Query(ctx, `
SELECT film_id, AVG(rating), COUNT(id)
FROM user_card
WHERE film_id = ANY($1) AND is_planned = false AND rating >= 1
GROUP BY film_id`, filmIDs)
	if err != nil {
		return 0, err
	}
	defer statRows.Close()
	stats := map[int]struct {
		avg   *float64
		count int
	}{}
	for statRows.Next() {
		var filmID int
		var avg *float64
		var count int
		if err := statRows.Scan(&filmID, &avg, &count); err != nil {
			return 0, err
		}
		stats[filmID] = struct {
			avg   *float64
			count int
		}{avg: avg, count: count}
	}
	if err := statRows.Err(); err != nil {
		return 0, err
	}
	contrarian := 0
	for _, ur := range userRatings {
		st, ok := stats[ur.filmID]
		if !ok {
			continue
		}
		if cardstats.IsContrarian(ur.rating, st.avg, st.count) {
			contrarian++
		}
	}
	return contrarian, nil
}
