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
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/franchises"
	"github.com/filmony/filmony/backend-go/internal/gamification"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/ratingcontrast"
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
	Films                []TopFilm
	TotalRated           int
	AverageRating        float64
	TopFilms             []TopFilm
	AllFilmsSorted       []TopFilm
	ActiveDays           map[time.Time]struct{}
	GenreOfMonth         *string
	GenreOfMonthCount    int
	TopDirectorName      *string
	TopDirectorCount     int
	TopDirectorKpID      *int64
	TopCountry           *string
	TopCountryCount      int
	NewCountriesCount    int
	GenreBreakdown       []DistributionItem
	DecadeBreakdown      []DecadeItem
	DirectorBreakdown    []DirectorItem
	FranchiseBreakdown   []FranchiseItem
	TopActorKpID         *int64
	TopActorName         *string
	TopActorCount        int
	ActorBreakdown       []ActorItem
	NewStamps            []Stamp
	MarathonsUnlocked    []Marathon
	CollectionDeltas     []CollectionDeltaItem
	Achievements         []AchievementItem
	PeakActivityDate     *string
	PeakActivityCount    int
	ActivityDays         []ActivityDay
	StreakCurrent        int
	StreakBestInPeriod   int
	DominantMoodAfter    *string
	DominantCompany      *string
	Ratings              []float64
	LongestFilmTitle     *string
	LongestFilmLength    *int
	LongestFilmID        *int64
	LongestFilmPosterURL *string
	ContrastRows         []ratingcontrast.Row
	FirstRatedAt         time.Time
}

var monthLimits = PeriodLimits{Directors: 5, Franchises: 5, Actors: 5}

type directorAcc struct {
	name  string
	count int
}

// BuildNative builds monthly recap JSON for one UTC calendar month.
func BuildNative(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year, month int) (json.RawMessage, error) {
	resp, err := buildResponse(ctx, pool, userID, year, month)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("marshal monthly recap: %w", err)
	}
	return raw, nil
}

func buildResponse(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year, month int) (Response, error) {
	if month < 1 || month > 12 || year < 2000 || year > 2100 {
		return Response{}, ErrInvalidMonth
	}
	start, end := MonthBounds(year, month)
	agg, err := BuildPeriodAggregate(ctx, pool, userID, start, end, monthLimits)
	if err != nil {
		return Response{}, err
	}
	if agg.TotalRated == 0 {
		return Response{}, ErrNotFound
	}

	prevY, prevM := PreviousCalendarMonth(year, month)
	prevTotal, prevAvg, vsTotal, vsAvg, err := vsPreviousMonth(ctx, pool, userID, agg.TotalRated, agg.AverageRating, prevY, prevM)
	if err != nil {
		return Response{}, err
	}

	contrast := monthlyContrast(agg.ContrastRows)
	daysSince, isReturn, isRecord, err := historySignals(ctx, pool, userID, start, agg.TotalRated, agg.FirstRatedAt)
	if err != nil {
		return Response{}, err
	}

	slugs := make([]string, 0, len(agg.CollectionDeltas))
	for _, c := range agg.CollectionDeltas {
		slugs = append(slugs, c.CollectionSlug)
	}
	totals, err := collectionFilmTotalsBySlug(ctx, pool, slugs)
	if err != nil {
		return Response{}, err
	}

	ffCtx := buildDigestContextForMonth(
		userID, year, month,
		agg.TotalRated, agg.Ratings,
		agg.GenreBreakdown, agg.DecadeBreakdown, agg.MarathonsUnlocked, agg.CollectionDeltas,
		agg.NewCountriesCount, agg.StreakBestInPeriod, totals,
	)
	funFacts := BuildFunFacts(ffCtx)

	hidden, err := IsHidden(ctx, pool, userID, year, month)
	if err != nil {
		return Response{}, err
	}

	resp := Response{
		Year:                    year,
		Month:                   month,
		MonthLabel:              MonthLabel(year, month),
		TotalRated:              agg.TotalRated,
		AverageRating:           agg.AverageRating,
		TopFilms:                agg.TopFilms,
		CoverPosters:            coverPostersFromFilms(agg.AllFilmsSorted, 9),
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
		PrevTotalRated:          prevTotal,
		PrevAverageRating:       prevAvg,
		RatingContrast:          contrast,
		DaysSincePreviousRating: daysSince,
		IsReturnMonth:           isReturn,
		IsRecordMonth:           isRecord,
		DominantMoodAfter:       agg.DominantMoodAfter,
		DominantCompany:         agg.DominantCompany,
		FunFacts:                funFacts,
		ActivityDays:            agg.ActivityDays,
		IsHidden:                hidden,
		LongestFilmTitle:        agg.LongestFilmTitle,
		LongestFilmLength:       agg.LongestFilmLength,
		LongestFilmID:           agg.LongestFilmID,
		LongestFilmPosterURL:    agg.LongestFilmPosterURL,
	}
	normalizeEmptySlices(&resp)
	resp.AverageRating = jsonSafeFloat(resp.AverageRating)
	if resp.VsPreviousAverageRating != nil {
		v := jsonSafeFloat(*resp.VsPreviousAverageRating)
		resp.VsPreviousAverageRating = &v
	}
	if resp.PrevAverageRating != nil {
		v := jsonSafeFloat(*resp.PrevAverageRating)
		resp.PrevAverageRating = &v
	}
	if resp.RatingContrast != nil {
		resp.RatingContrast.AgreementPercent = jsonSafeFloat(resp.RatingContrast.AgreementPercent)
		if resp.RatingContrast.AvgDelta != nil {
			v := jsonSafeFloat(*resp.RatingContrast.AvgDelta)
			resp.RatingContrast.AvgDelta = &v
		}
	}
	return resp, nil
}

func normalizeEmptySlices(r *Response) {
	if r.TopFilms == nil {
		r.TopFilms = []TopFilm{}
	}
	if r.CoverPosters == nil {
		r.CoverPosters = []string{}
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
	if r.ActivityDays == nil {
		r.ActivityDays = []ActivityDay{}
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

	sqlRows, err := db.New(pool).ListMonthlyRecapPeriodUserCards(ctx, monthlyRecapWindow(userID, start, end))
	if err != nil {
		return PeriodAggregate{}, err
	}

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
	bestLongestLen := -1
	var bestLongestRating float64
	var bestLongestTitle *string
	var bestLongestFilmID *int64
	var bestLongestPoster *string

	for _, row := range sqlRows {
		cardID := int64(row.ID)
		var filmID, catalogID *int64
		if row.FilmID.Valid {
			v := int64(row.FilmID.Int32)
			filmID = &v
		}
		if row.CatalogItemID.Valid {
			v := int64(row.CatalogItemID.Int32)
			catalogID = &v
		}
		rating := row.Rating
		displayTitle := pgconv.TextPtr(row.DisplayTitle)
		displayCover := pgconv.TextPtr(row.DisplayCoverUrl)
		var company, moodAfter *string
		if row.Company != "" {
			c := row.Company
			company = &c
		}
		if row.MoodAfter != "" {
			m := row.MoodAfter
			moodAfter = &m
		}
		completed := row.CompletedAt.Time
		if !row.CompletedAt.Valid {
			completed = time.Time{}
		}
		filmTitle := pgconv.TextPtr(row.Title)
		poster := pgconv.TextPtr(row.PosterUrl)
		genres := filmjson.SliceFromJSON(row.Genres)
		countries := filmjson.SliceFromJSON(row.Countries)
		year := pgconv.Int4Ptr(row.Year)
		var dirKpID *int64
		if row.PrimaryDirectorKinopoiskID.Valid {
			v := int64(row.PrimaryDirectorKinopoiskID.Int32)
			dirKpID = &v
		}
		dirName := pgconv.TextPtr(row.PrimaryDirectorName)
		franchiseKey := pgconv.TextPtr(row.FranchiseKey)
		rating = jsonSafeFloat(rating)
		ratingSum += rating
		agg.Ratings = append(agg.Ratings, rating)

		completed = completed.UTC()
		if agg.FirstRatedAt.IsZero() || completed.Before(agg.FirstRatedAt) {
			agg.FirstRatedAt = completed
		}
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
		if filmID != nil {
			agg.ContrastRows = append(agg.ContrastRows, ratingcontrast.Row{
				UserRating:      rating,
				RatingKinopoisk: float8Ptr(row.RatingKinopoisk),
				RatingIMDB:      float8Ptr(row.RatingImdb),
				FilmID:          int(*filmID),
				FilmTitle:       title,
				CardID:          int(cardID),
			})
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

		if row.FilmLength.Valid {
			flen := int(row.FilmLength.Int32)
			if flen > bestLongestLen || (flen == bestLongestLen && rating > bestLongestRating) {
				bestLongestLen = flen
				bestLongestRating = rating
				t := title
				bestLongestTitle = &t
				bestLongestFilmID = filmID
				bestLongestPoster = posterURL
			}
		}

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

	if bestLongestLen >= 0 {
		l := bestLongestLen
		agg.LongestFilmLength = &l
		agg.LongestFilmTitle = bestLongestTitle
		agg.LongestFilmID = bestLongestFilmID
		agg.LongestFilmPosterURL = bestLongestPoster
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
	agg.ActivityDays = activityDaysFromMap(dayActivity)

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
	streakCur, err := streaks.CurrentAt(ctx, db.New(pool), userID, anchor)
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

func coverPostersFromFilms(films []TopFilm, limit int) []string {
	if limit <= 0 {
		return []string{}
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, limit)
	for _, f := range films {
		if f.PosterURL == nil {
			continue
		}
		u := strings.TrimSpace(*f.PosterURL)
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func activityDaysFromMap(dayActivity map[string]int) []ActivityDay {
	if len(dayActivity) == 0 {
		return []ActivityDay{}
	}
	dates := make([]string, 0, len(dayActivity))
	for d := range dayActivity {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	out := make([]ActivityDay, 0, len(dates))
	for _, d := range dates {
		out = append(out, ActivityDay{Date: d, Count: dayActivity[d]})
	}
	return out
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

func monthlyRecapWindow(userID uuid.UUID, start, end time.Time) db.ListMonthlyRecapPeriodUserCardsParams {
	return db.ListMonthlyRecapPeriodUserCardsParams{
		UserID:        pgconv.UUID(userID),
		CompletedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
	}
}

func countNewCountriesBefore(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, windowStart time.Time, monthCountries map[string]struct{}) (int, error) {
	if len(monthCountries) == 0 {
		return 0, nil
	}
	countryRows, err := db.New(pool).ListMonthlyRecapPriorFilmCountries(ctx, db.ListMonthlyRecapPriorFilmCountriesParams{
		UserID:      pgconv.UUID(userID),
		CompletedAt: pgtype.Timestamptz{Time: windowStart, Valid: true},
	})
	if err != nil {
		return 0, err
	}
	prior := map[string]struct{}{}
	for _, raw := range countryRows {
		for _, c := range filmjson.SliceFromJSON(raw) {
			c = strings.TrimSpace(c)
			if c != "" {
				prior[c] = struct{}{}
			}
		}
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
	sqlRows, err := db.New(pool).ListMonthlyRecapMarathonAchievements(ctx, db.ListMonthlyRecapMarathonAchievementsParams{
		UserID:       pgconv.UUID(userID),
		UnlockedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		UnlockedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	var items []Marathon
	for _, row := range sqlRows {
		slug, title := row.Slug, row.Title
		ctxJSON := row.UnlockContext
		unlocked := row.UnlockedAt.Time
		if !row.UnlockedAt.Valid {
			unlocked = time.Time{}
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
	return items, nil
}

func actorBreakdownInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time, limit int) ([]ActorItem, error) {
	sqlRows, err := db.New(pool).ListMonthlyRecapTopActors(ctx, db.ListMonthlyRecapTopActorsParams{
		UserID:        pgconv.UUID(userID),
		CompletedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
		Limit:         int32(limit),
	})
	if err != nil {
		return nil, err
	}
	var items []ActorItem
	for _, row := range sqlRows {
		items = append(items, ActorItem{KinopoiskID: int64(row.KinopoiskID), Label: row.Name, Count: int(row.RatedCount)})
	}
	return items, nil
}

func collectionDeltasInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time) ([]CollectionDeltaItem, error) {
	win := monthlyRecapWindow(userID, start, end)
	sqlRows, err := db.New(pool).ListMonthlyRecapCollectionDeltas(ctx, db.ListMonthlyRecapCollectionDeltasParams(win))
	if err != nil {
		return nil, err
	}
	var items []CollectionDeltaItem
	for _, row := range sqlRows {
		items = append(items, CollectionDeltaItem{
			CollectionSlug:     row.Slug,
			Title:              row.Title,
			FilmsRatedInPeriod: int(row.RatedCount),
		})
	}
	return items, nil
}

func achievementsInWindow(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, start, end time.Time) ([]AchievementItem, error) {
	sqlRows, err := db.New(pool).ListMonthlyRecapAchievementsUnlocked(ctx, db.ListMonthlyRecapAchievementsUnlockedParams{
		UserID:       pgconv.UUID(userID),
		UnlockedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		UnlockedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	var items []AchievementItem
	for _, row := range sqlRows {
		rarity := pgconv.NumericPtr(row.RarityPercent)
		if rarity != nil {
			safe := jsonSafeFloat(*rarity)
			rarity = &safe
		}
		items = append(items, AchievementItem{Slug: row.Slug, Title: row.Title, RarityPercent: rarity})
	}
	return items, nil
}

func collectionFilmTotalsBySlug(ctx context.Context, pool *pgxpool.Pool, slugs []string) (map[string]int, error) {
	if len(slugs) == 0 {
		return map[string]int{}, nil
	}
	sqlRows, err := db.New(pool).ListCollectionFilmCountsBySlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, row := range sqlRows {
		out[row.Slug] = int(row.Column2)
	}
	return out, nil
}

func previousPeriodDeltas(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, prevStart, prevEnd time.Time, totalRated int, avg float64) (*int, *float64, *int, *float64, error) {
	row, err := db.New(pool).GetMonthlyRecapPreviousPeriodStats(ctx, db.GetMonthlyRecapPreviousPeriodStatsParams{
		UserID:        pgconv.UUID(userID),
		CompletedAt:   pgtype.Timestamptz{Time: prevStart, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: prevEnd, Valid: true},
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}
	prevTotal := int(row.RatedCount)
	var prevAvg *float64
	if row.AvgRating != 0 || prevTotal > 0 {
		avgVal := row.AvgRating
		prevAvg = &avgVal
	}
	if prevTotal == 0 {
		return nil, nil, nil, nil, nil
	}
	prevAvgVal := 0.0
	if prevAvg != nil {
		prevAvgVal = round1(*prevAvg)
		prevAvg = &prevAvgVal
	}
	deltaTotal := totalRated - prevTotal
	deltaAvg := round1(avg - prevAvgVal)
	prevTotalCopy := prevTotal
	return &prevTotalCopy, prevAvg, &deltaTotal, &deltaAvg, nil
}

func vsPreviousMonth(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, totalRated int, avg float64, prevYear, prevMonth int) (*int, *float64, *int, *float64, error) {
	prevStart, prevEnd := MonthBounds(prevYear, prevMonth)
	return previousPeriodDeltas(ctx, pool, userID, prevStart, prevEnd, totalRated, avg)
}

func float8Ptr(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}
