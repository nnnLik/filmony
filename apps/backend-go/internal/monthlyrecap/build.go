package monthlyrecap

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/franchises"
	"github.com/filmony/filmony/backend-go/internal/gamification"
	"github.com/filmony/filmony/backend-go/internal/streaks"
)

// PeriodLimits caps list sizes (month: 5/5/5, week: 3/3/3).
type PeriodLimits struct {
	Directors  int
	Franchises int
	Actors     int
}

// PeriodAggregate is window stats shared by monthly recap and weekly digest.
type PeriodAggregate struct {
	Films              []TopFilm
	TotalRated         int
	AverageRating      float64
	TopFilms           []TopFilm
	AllFilmsSorted     []TopFilm
	ActiveDays         map[time.Time]struct{}
	GenreOfMonth       *string
	GenreOfMonthCount  int
	TopDirectorName    *string
	TopDirectorCount   int
	TopDirectorKpID    *int64
	TopCountry         *string
	TopCountryCount    int
	NewCountriesCount  int
	GenreBreakdown     []DistributionItem
	DecadeBreakdown    []DecadeItem
	DirectorBreakdown  []DirectorItem
	FranchiseBreakdown []FranchiseItem
	TopActorKpID       *int64
	TopActorName       *string
	TopActorCount      int
	ActorBreakdown     []ActorItem
	NewStamps          []Stamp
	MarathonsUnlocked  []Marathon
	CollectionDeltas   []CollectionDeltaItem
	Achievements       []AchievementItem
	PeakActivityDate   *string
	PeakActivityCount  int
	StreakCurrent      int
	StreakBestInPeriod int
	DominantMoodAfter  *string
	DominantCompany    *string
	Ratings            []float64
}

var monthLimits = PeriodLimits{Directors: 5, Franchises: 5, Actors: 5}

type directorAcc struct {
	name  string
	count int
}

// BuildNative builds monthly recap JSON for one UTC calendar month.
func BuildNative(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year, month int) (json.RawMessage, error) {
	if month < 1 || month > 12 || year < 2000 || year > 2100 {
		return nil, ErrInvalidMonth
	}
	start, end := MonthBounds(year, month)
	agg, err := BuildPeriodAggregate(ctx, pool, userID, start, end, monthLimits)
	if err != nil {
		return nil, err
	}
	if agg.TotalRated == 0 {
		return nil, ErrNotFound
	}

	prevY, prevM := PreviousCalendarMonth(year, month)
	vsTotal, vsAvg, err := vsPreviousMonth(ctx, pool, userID, agg.TotalRated, agg.AverageRating, prevY, prevM)
	if err != nil {
		return nil, err
	}

	slugs := make([]string, 0, len(agg.CollectionDeltas))
	for _, c := range agg.CollectionDeltas {
		slugs = append(slugs, c.CollectionSlug)
	}
	totals, err := collectionFilmTotalsBySlug(ctx, pool, slugs)
	if err != nil {
		return nil, err
	}

	ffCtx := buildDigestContextForMonth(
		userID, year, month,
		agg.TotalRated, agg.Ratings,
		agg.GenreBreakdown, agg.DecadeBreakdown, agg.MarathonsUnlocked, agg.CollectionDeltas,
		agg.NewCountriesCount, agg.StreakBestInPeriod, totals,
	)
	funFacts := BuildFunFacts(ffCtx)

	resp := Response{
		Year:                    year,
		Month:                   month,
		MonthLabel:              MonthLabel(year, month),
		TotalRated:              agg.TotalRated,
		AverageRating:           agg.AverageRating,
		TopFilms:                agg.TopFilms,
		NewStamps:               agg.NewStamps,
		MarathonsUnlocked:       agg.MarathonsUnlocked,
		PeakActivityDate:        agg.PeakActivityDate,
		PeakActivityCount:       agg.PeakActivityCount,
		GenreOfMonth:            agg.GenreOfMonth,
		GenreOfMonthCount:       agg.GenreOfMonthCount,
		TopDirectorName:         agg.TopDirectorName,
		TopDirectorCount:        agg.TopDirectorCount,
		TopDirectorKinopoiskID:  agg.TopDirectorKpID,
		TopCountry:              agg.TopCountry,
		TopCountryCount:         agg.TopCountryCount,
		NewCountriesCount:       agg.NewCountriesCount,
		GenreBreakdown:          agg.GenreBreakdown,
		DecadeBreakdown:         agg.DecadeBreakdown,
		DirectorBreakdown:       agg.DirectorBreakdown,
		FranchiseBreakdown:      agg.FranchiseBreakdown,
		TopActorKinopoiskID:     agg.TopActorKpID,
		TopActorName:            agg.TopActorName,
		TopActorCount:           agg.TopActorCount,
		ActorBreakdown:          agg.ActorBreakdown,
		CollectionDeltas:        agg.CollectionDeltas,
		AchievementsUnlocked:    agg.Achievements,
		StreakCurrent:           agg.StreakCurrent,
		StreakBestInPeriod:      agg.StreakBestInPeriod,
		VsPreviousTotalRated:    vsTotal,
		VsPreviousAverageRating: vsAvg,
		DominantMoodAfter:       agg.DominantMoodAfter,
		DominantCompany:         agg.DominantCompany,
		FunFacts:                funFacts,
	}
	normalizeEmptySlices(&resp)
	resp.AverageRating = jsonSafeFloat(resp.AverageRating)
	if resp.VsPreviousAverageRating != nil {
		v := jsonSafeFloat(*resp.VsPreviousAverageRating)
		resp.VsPreviousAverageRating = &v
	}
	raw, err := json.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("marshal monthly recap: %w", err)
	}
	return raw, nil
}

func normalizeEmptySlices(r *Response) {
	if r.TopFilms == nil {
		r.TopFilms = []TopFilm{}
	}
	if r.NewStamps == nil {
		r.NewStamps = []Stamp{}
	}
	if r.MarathonsUnlocked == nil {
		r.MarathonsUnlocked = []Marathon{}
	}
	if r.GenreBreakdown == nil {
		r.GenreBreakdown = []DistributionItem{}
	}
	if r.DecadeBreakdown == nil {
		r.DecadeBreakdown = []DecadeItem{}
	}
	if r.DirectorBreakdown == nil {
		r.DirectorBreakdown = []DirectorItem{}
	}
	if r.FranchiseBreakdown == nil {
		r.FranchiseBreakdown = []FranchiseItem{}
	}
	if r.ActorBreakdown == nil {
		r.ActorBreakdown = []ActorItem{}
	}
	if r.CollectionDeltas == nil {
		r.CollectionDeltas = []CollectionDeltaItem{}
	}
	if r.AchievementsUnlocked == nil {
		r.AchievementsUnlocked = []AchievementItem{}
	}
	if r.FunFacts == nil {
		r.FunFacts = []string{}
	}
}

// BuildPeriodAggregate aggregates rated cards in [start, end).
func BuildPeriodAggregate(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time, limits PeriodLimits) (PeriodAggregate, error) {
	if limits.Directors <= 0 {
		limits.Directors = 5
	}
	if limits.Franchises <= 0 {
		limits.Franchises = 5
	}
	if limits.Actors <= 0 {
		limits.Actors = 5
	}

	rows, err := pool.Query(ctx, `
SELECT uc.id, uc.film_id, uc.catalog_item_id, uc.rating, uc.display_title, uc.display_cover_url,
       uc.company, uc.mood_after,
       COALESCE(uc.completed_at, uc.created_at) AS completed_at,
       f.title, f.poster_url, f.genres, f.countries, f.year,
       f.primary_director_kinopoisk_id, f.primary_director_name, f.franchise_key
FROM user_card uc
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3`, userID, start, end)
	if err != nil {
		return PeriodAggregate{}, err
	}
	defer rows.Close()

	genreCount := map[string]int{}
	directorCount := map[int64]directorAcc{}
	franchiseCount := map[string]int{}
	countryCount := map[string]int{}
	decadeCount := map[int]int{}
	moodCount := map[string]int{}
	companyCount := map[string]int{}
	monthCountries := map[string]struct{}{}
	activeDays := map[time.Time]struct{}{}

	var agg PeriodAggregate
	var ratingSum float64
	dayActivity := map[string]int{}

	for rows.Next() {
		var cardID int64
		var filmID, catalogID *int64
		var rating float64
		var displayTitle, displayCover *string
		var company, moodAfter *string
		var completed time.Time
		var filmTitle, poster *string
		var genres, countries filmjson.StringArray
		var year *int
		var dirKpID *int64
		var dirName *string
		var franchiseKey *string

		if err := rows.Scan(&cardID, &filmID, &catalogID, &rating, &displayTitle, &displayCover,
			&company, &moodAfter, &completed, &filmTitle, &poster, &genres, &countries, &year,
			&dirKpID, &dirName, &franchiseKey); err != nil {
			return PeriodAggregate{}, err
		}
		rating = jsonSafeFloat(rating)
		ratingSum += rating
		agg.Ratings = append(agg.Ratings, rating)

		completed = completed.UTC()
		day := time.Date(completed.Year(), completed.Month(), completed.Day(), 0, 0, 0, 0, time.UTC)
		activeDays[day] = struct{}{}
		dayKey := day.Format("2006-01-02")
		dayActivity[dayKey]++

		title := "Без названия"
		if filmTitle != nil && strings.TrimSpace(*filmTitle) != "" {
			title = strings.TrimSpace(*filmTitle)
		} else if displayTitle != nil && strings.TrimSpace(*displayTitle) != "" {
			title = strings.TrimSpace(*displayTitle)
		}
		var posterURL *string
		if poster != nil && strings.TrimSpace(*poster) != "" {
			posterURL = poster
		} else if displayCover != nil && strings.TrimSpace(*displayCover) != "" {
			posterURL = displayCover
		}
		agg.Films = append(agg.Films, TopFilm{
			CardID:        cardID,
			FilmID:        filmID,
			CatalogItemID: catalogID,
			Title:         title,
			PosterURL:     posterURL,
			Rating:        rating,
		})

		for _, g := range genres {
			g = strings.TrimSpace(g)
			if g != "" {
				genreCount[g]++
			}
		}
		if dirKpID != nil {
			id := *dirKpID
			name := strings.TrimSpace(ptrStr(dirName))
			if name == "" {
				name = fmt.Sprintf("Режиссёр #%d", id)
			}
			prev := directorCount[id]
			if prev.name == "" {
				prev.name = name
			}
			prev.count++
			directorCount[id] = prev
		}
		if franchiseKey != nil {
			k := strings.TrimSpace(*franchiseKey)
			if k != "" {
				franchiseCount[k]++
			}
		}
		for _, c := range countries {
			c = strings.TrimSpace(c)
			if c != "" {
				countryCount[c]++
				monthCountries[c] = struct{}{}
			}
		}
		if year != nil {
			decade := (*year / 10) * 10
			decadeCount[decade]++
		}
		if moodAfter != nil {
			m := strings.TrimSpace(*moodAfter)
			if m != "" {
				moodCount[m]++
			}
		}
		if company != nil {
			c := strings.TrimSpace(*company)
			if c != "" {
				companyCount[c]++
			}
		}
	}
	if err := rows.Err(); err != nil {
		return PeriodAggregate{}, err
	}

	agg.TotalRated = len(agg.Films)
	if agg.TotalRated == 0 {
		return agg, nil
	}
	agg.AverageRating = round1(ratingSum / float64(agg.TotalRated))
	agg.AllFilmsSorted = append([]TopFilm(nil), agg.Films...)
	sort.Slice(agg.AllFilmsSorted, func(i, j int) bool {
		if agg.AllFilmsSorted[i].Rating != agg.AllFilmsSorted[j].Rating {
			return agg.AllFilmsSorted[i].Rating > agg.AllFilmsSorted[j].Rating
		}
		return agg.AllFilmsSorted[i].CardID > agg.AllFilmsSorted[j].CardID
	})
	if len(agg.AllFilmsSorted) > 3 {
		agg.TopFilms = append([]TopFilm(nil), agg.AllFilmsSorted[:3]...)
	} else {
		agg.TopFilms = append([]TopFilm(nil), agg.AllFilmsSorted...)
	}

	peakDate, peakCount := peakDay(dayActivity)
	agg.PeakActivityDate = peakDate
	agg.PeakActivityCount = peakCount

	if g, c := topCounter(genreCount); g != "" {
		agg.GenreOfMonth = &g
		agg.GenreOfMonthCount = c
	}
	agg.GenreBreakdown = topDistribution(genreCount, 5)

	if c, n := topCounter(countryCount); c != "" {
		agg.TopCountry = &c
		agg.TopCountryCount = n
	}

	agg.DecadeBreakdown = decadesFromCounter(decadeCount)
	for id, acc := range directorCount {
		if agg.TopDirectorName == nil || acc.count > agg.TopDirectorCount ||
			(acc.count == agg.TopDirectorCount && acc.name > *agg.TopDirectorName) {
			agg.TopDirectorCount = acc.count
			agg.TopDirectorKpID = &id
			n := acc.name
			agg.TopDirectorName = &n
		}
	}
	agg.DirectorBreakdown = directorsBreakdown(directorCount, limits.Directors)

	franchiseKeys := topKeysByCount(franchiseCount, limits.Franchises)
	for _, key := range franchiseKeys {
		label, _ := franchises.ResolveLabel(ctx, pool, key)
		agg.FranchiseBreakdown = append(agg.FranchiseBreakdown, FranchiseItem{
			FranchiseKey: key,
			Label:        label,
			Count:        franchiseCount[key],
		})
	}

	newCountries, err := countNewCountriesBefore(ctx, pool, userID, start, monthCountries)
	if err != nil {
		return PeriodAggregate{}, err
	}
	agg.NewCountriesCount = newCountries

	agg.NewStamps, err = stampsInWindow(ctx, pool, userID, start, end)
	if err != nil {
		return PeriodAggregate{}, err
	}
	agg.MarathonsUnlocked, err = marathonsInWindow(ctx, pool, userID, start, end)
	if err != nil {
		return PeriodAggregate{}, err
	}
	agg.ActorBreakdown, err = actorBreakdownInWindow(ctx, pool, userID, start, end, limits.Actors)
	if err != nil {
		return PeriodAggregate{}, err
	}
	if len(agg.ActorBreakdown) > 0 {
		a := agg.ActorBreakdown[0]
		agg.TopActorKpID = &a.KinopoiskID
		name := a.Label
		agg.TopActorName = &name
		agg.TopActorCount = a.Count
	}
	agg.CollectionDeltas, err = collectionDeltasInWindow(ctx, pool, userID, start, end)
	if err != nil {
		return PeriodAggregate{}, err
	}
	agg.Achievements, err = achievementsInWindow(ctx, pool, userID, start, end)
	if err != nil {
		return PeriodAggregate{}, err
	}

	endDate := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	anchor := endDate.AddDate(0, 0, -1)
	streakCur, err := streaks.CurrentAt(ctx, pool, userID, anchor)
	if err != nil {
		return PeriodAggregate{}, err
	}
	agg.StreakCurrent = streakCur
	agg.StreakBestInPeriod = MaxConsecutiveDaysInWindow(activeDays, start, end)
	agg.ActiveDays = activeDays

	if m, _ := topCounter(moodCount); m != "" {
		agg.DominantMoodAfter = &m
	}
	if c, _ := topCounter(companyCount); c != "" {
		agg.DominantCompany = &c
	}

	return agg, nil
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func peakDay(dayActivity map[string]int) (*string, int) {
	if len(dayActivity) == 0 {
		return nil, 0
	}
	var bestDate string
	bestCount := 0
	for d, c := range dayActivity {
		if c > bestCount {
			bestDate, bestCount = d, c
		}
	}
	if bestDate == "" {
		return nil, 0
	}
	return &bestDate, bestCount
}

func topCounter(m map[string]int) (string, int) {
	var bestK string
	bestV := 0
	for k, v := range m {
		if v > bestV {
			bestK, bestV = k, v
		}
	}
	return bestK, bestV
}

func topDistribution(m map[string]int, limit int) []DistributionItem {
	type kv struct {
		k string
		v int
	}
	var list []kv
	for k, v := range m {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v != list[j].v {
			return list[i].v > list[j].v
		}
		return list[i].k < list[j].k
	})
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]DistributionItem, 0, len(list))
	for _, it := range list {
		out = append(out, DistributionItem{Label: it.k, Count: it.v})
	}
	return out
}

func decadesFromCounter(decadeCount map[int]int) []DecadeItem {
	decades := make([]int, 0, len(decadeCount))
	for d := range decadeCount {
		decades = append(decades, d)
	}
	sort.Ints(decades)
	out := make([]DecadeItem, 0, len(decades))
	for _, d := range decades {
		out = append(out, DecadeItem{
			DecadeStart: d,
			Label:       fmt.Sprintf("%d-е", d),
			Count:       decadeCount[d],
		})
	}
	return out
}

type dirPair struct {
	id    int64
	name  string
	count int
}

func directorsBreakdown(directorCount map[int64]directorAcc, limit int) []DirectorItem {
	pairs := make([]dirPair, 0, len(directorCount))
	for id, acc := range directorCount {
		pairs = append(pairs, dirPair{id, acc.name, acc.count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].name < pairs[j].name
	})
	if len(pairs) > limit {
		pairs = pairs[:limit]
	}
	out := make([]DirectorItem, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, DirectorItem{KinopoiskID: p.id, Label: p.name, Count: p.count})
	}
	return out
}

func topKeysByCount(m map[string]int, limit int) []string {
	type kv struct {
		k string
		v int
	}
	var list []kv
	for k, v := range m {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].v != list[j].v {
			return list[i].v > list[j].v
		}
		return list[i].k < list[j].k
	})
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]string, 0, len(list))
	for _, it := range list {
		out = append(out, it.k)
	}
	return out
}

func countNewCountriesBefore(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, windowStart time.Time, monthCountries map[string]struct{}) (int, error) {
	if len(monthCountries) == 0 {
		return 0, nil
	}
	rows, err := pool.Query(ctx, `
SELECT f.countries FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) < $2`, userID, windowStart)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	prior := map[string]struct{}{}
	for rows.Next() {
		var countries filmjson.StringArray
		if err := rows.Scan(&countries); err != nil {
			return 0, err
		}
		for _, c := range countries {
			c = strings.TrimSpace(c)
			if c != "" {
				prior[c] = struct{}{}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	newN := 0
	for c := range monthCountries {
		if _, ok := prior[c]; !ok {
			newN++
		}
	}
	return newN, nil
}

func stampsInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time) ([]Stamp, error) {
	res, err := gamification.ComputePassportStamps(ctx, pool, userID)
	if err != nil {
		return nil, err
	}
	var items []Stamp
	for _, st := range res.Stamps {
		if !st.Unlocked || st.UnlockedAt == nil {
			continue
		}
		at := st.UnlockedAt.UTC()
		if at.Before(start) || !at.Before(end) {
			continue
		}
		items = append(items, Stamp{
			StampID:    st.StampID,
			Title:      st.Title,
			UnlockedAt: at.Format(time.RFC3339),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].UnlockedAt < items[j].UnlockedAt
	})
	return items, nil
}

func marathonsInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time) ([]Marathon, error) {
	rows, err := pool.Query(ctx, `
SELECT a.slug, a.title, ua.unlock_context, ua.unlocked_at
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1 AND a.kind = 'marathon'
  AND ua.unlocked_at >= $2 AND ua.unlocked_at < $3
ORDER BY ua.unlocked_at ASC`, userID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Marathon
	for rows.Next() {
		var slug, title string
		var ctxJSON []byte
		var unlocked time.Time
		if err := rows.Scan(&slug, &title, &ctxJSON, &unlocked); err != nil {
			return nil, err
		}
		label := title
		if len(ctxJSON) > 0 {
			var m map[string]any
			if json.Unmarshal(ctxJSON, &m) == nil {
				if director, ok := m["director_name"].(string); ok && strings.TrimSpace(director) != "" {
					label = title + ": " + strings.TrimSpace(director)
				}
			}
		}
		items = append(items, Marathon{
			Kind:       "marathon",
			Key:        slug,
			Label:      label,
			UnlockedAt: unlocked.UTC().Format(time.RFC3339),
		})
	}
	return items, rows.Err()
}

func actorBreakdownInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time, limit int) ([]ActorItem, error) {
	rows, err := pool.Query(ctx, `
SELECT p.kinopoisk_id, p.name, COUNT(uc.id)::int
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN film_actor fa ON fa.film_id = f.id
JOIN person p ON p.id = fa.person_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3
GROUP BY p.kinopoisk_id, p.name
ORDER BY COUNT(uc.id) DESC, p.name ASC, p.kinopoisk_id ASC
LIMIT $4`, userID, start, end, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ActorItem
	for rows.Next() {
		var kpID int64
		var name string
		var count int
		if err := rows.Scan(&kpID, &name, &count); err != nil {
			return nil, err
		}
		items = append(items, ActorItem{KinopoiskID: kpID, Label: name, Count: count})
	}
	return items, rows.Err()
}

func collectionDeltasInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time) ([]CollectionDeltaItem, error) {
	rows, err := pool.Query(ctx, `
SELECT c.slug, c.title, COUNT(uc.id)::int
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN collection_film cf ON cf.film_id = f.id
JOIN collection c ON c.id = cf.collection_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3
GROUP BY c.id, c.slug, c.title
ORDER BY COUNT(uc.id) DESC, c.title ASC, c.slug ASC`, userID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []CollectionDeltaItem
	for rows.Next() {
		var slug, title string
		var count int
		if err := rows.Scan(&slug, &title, &count); err != nil {
			return nil, err
		}
		items = append(items, CollectionDeltaItem{
			CollectionSlug:     slug,
			Title:              title,
			FilmsRatedInPeriod: count,
		})
	}
	return items, rows.Err()
}

func achievementsInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time) ([]AchievementItem, error) {
	rows, err := pool.Query(ctx, `
SELECT a.slug, a.title, a.rarity_percent
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1
  AND ua.unlocked_at >= $2 AND ua.unlocked_at < $3
ORDER BY ua.unlocked_at ASC`, userID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []AchievementItem
	for rows.Next() {
		var slug, title string
		var rarity *float64
		if err := rows.Scan(&slug, &title, &rarity); err != nil {
			return nil, err
		}
		if rarity != nil {
			safe := jsonSafeFloat(*rarity)
			rarity = &safe
		}
		items = append(items, AchievementItem{Slug: slug, Title: title, RarityPercent: rarity})
	}
	return items, rows.Err()
}

func collectionFilmTotalsBySlug(ctx context.Context, pool *pgxpool.Pool, slugs []string) (map[string]int, error) {
	if len(slugs) == 0 {
		return map[string]int{}, nil
	}
	rows, err := pool.Query(ctx, `
SELECT c.slug, COUNT(cf.id)::int
FROM collection c
JOIN collection_film cf ON cf.collection_id = c.id
WHERE c.slug = ANY($1)
GROUP BY c.slug`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var slug string
		var count int
		if err := rows.Scan(&slug, &count); err != nil {
			return nil, err
		}
		out[slug] = count
	}
	return out, rows.Err()
}

func vsPreviousMonth(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, totalRated int, avg float64, prevYear, prevMonth int) (*int, *float64, error) {
	prevStart, prevEnd := MonthBounds(prevYear, prevMonth)
	var prevTotal int
	var prevAvg *float64
	err := pool.QueryRow(ctx, `
SELECT COUNT(*)::int, AVG(uc.rating)
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3`, userID, prevStart, prevEnd).Scan(&prevTotal, &prevAvg)
	if err != nil {
		return nil, nil, err
	}
	if prevTotal == 0 {
		return nil, nil, nil
	}
	prevAvgVal := 0.0
	if prevAvg != nil {
		prevAvgVal = round1(*prevAvg)
	}
	deltaTotal := totalRated - prevTotal
	deltaAvg := round1(avg - prevAvgVal)
	return &deltaTotal, &deltaAvg, nil
}

// VsPreviousWeek compares totals to the prior ISO week window.
func VsPreviousWeek(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, windowStart time.Time, totalRated int, avg float64) (*int, *float64, error) {
	prevEnd := windowStart
	prevStart := windowStart.AddDate(0, 0, -7)
	var prevTotal int
	var prevAvg *float64
	err := pool.QueryRow(ctx, `
SELECT COUNT(*)::int, AVG(uc.rating)
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3`, userID, prevStart, prevEnd).Scan(&prevTotal, &prevAvg)
	if err != nil {
		return nil, nil, err
	}
	if prevTotal == 0 {
		return nil, nil, nil
	}
	prevAvgVal := 0.0
	if prevAvg != nil {
		prevAvgVal = round1(*prevAvg)
	}
	deltaTotal := totalRated - prevTotal
	deltaAvg := round1(avg - prevAvgVal)
	return &deltaTotal, &deltaAvg, nil
}
