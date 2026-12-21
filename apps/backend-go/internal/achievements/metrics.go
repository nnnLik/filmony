package achievements

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/cardstats"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
func ComputeMetrics(ctx context.Context, queries *db.Queries, userID uuid.UUID) (Metrics, error) {
	sqlRows, err := queries.ListRatedUserCardsWithFilmForMetrics(ctx, pgconv.UUID(userID))
	if err != nil {
		return Metrics{}, err
	}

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
	for _, row := range sqlRows {
		completed := pgconv.TimestamptzPtr(row.CompletedAt)
		created := row.CreatedAt.Time
		r := ratedRow{
			id:           int64(row.ID),
			rating:       row.Rating,
			completed:    completed,
			created:      created,
			year:         pgconv.Int4Ptr(row.Year),
			genres:       jsonStringSlice(row.Genres),
			countries:    jsonStringSlice(row.Countries),
			director:     pgconv.Int4Ptr(row.PrimaryDirectorKinopoiskID),
			directorName: pgconv.TextPtr(row.PrimaryDirectorName),
			franchise:    pgconv.TextPtr(row.FranchiseKey),
		}
		cards = append(cards, r)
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

	contrarian, err := countContrarian(ctx, queries, userID)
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

func jsonStringSlice(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func countContrarian(ctx context.Context, queries *db.Queries, userID uuid.UUID) (int, error) {
	rows, err := queries.ListUserFilmRatingsForContrarian(ctx, pgconv.UUID(userID))
	if err != nil {
		return 0, err
	}
	type pair struct {
		filmID int
		rating float64
	}
	var userRatings []pair
	filmSet := map[int]struct{}{}
	for _, row := range rows {
		if !row.FilmID.Valid {
			continue
		}
		p := pair{filmID: int(row.FilmID.Int32), rating: row.Rating}
		userRatings = append(userRatings, p)
		filmSet[p.filmID] = struct{}{}
	}
	if len(userRatings) == 0 {
		return 0, nil
	}
	filmIDs := make([]int32, 0, len(filmSet))
	for id := range filmSet {
		filmIDs = append(filmIDs, int32(id))
	}
	statRows, err := queries.ListCommunityRatingStatsByFilmIDs(ctx, filmIDs)
	if err != nil {
		return 0, err
	}
	stats := map[int]struct {
		avg   *float64
		count int
	}{}
	for _, row := range statRows {
		if !row.FilmID.Valid {
			continue
		}
		filmID := int(row.FilmID.Int32)
		avg := row.Avg
		stats[filmID] = struct {
			avg   *float64
			count int
		}{avg: &avg, count: int(row.Count)}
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
