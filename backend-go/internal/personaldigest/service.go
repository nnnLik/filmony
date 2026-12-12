package personaldigest

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/controversy"
	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
)

var weekLimits = monthlyrecap.PeriodLimits{Directors: 3, Franchises: 3, Actors: 3}

var ruMonthsShort = []string{
	"",
	"янв", "фев", "мар", "апр", "май", "июн",
	"июл", "авг", "сен", "окт", "ноя", "дек",
}

func formatWeekPeriodLabel(start, endExclusive time.Time) string {
	endDate := endExclusive.Add(-time.Second).UTC()
	startDate := start.UTC()
	startPart := fmt.Sprintf("%d %s", startDate.Day(), ruMonthsShort[int(startDate.Month())])
	endPart := fmt.Sprintf("%d %s", endDate.Day(), ruMonthsShort[int(endDate.Month())])
	if startDate.Year() != endDate.Year() {
		startPart = fmt.Sprintf("%s %d", startPart, startDate.Year())
		endPart = fmt.Sprintf("%s %d", endPart, endDate.Year())
	}
	return startPart + " – " + endPart
}

// BuildWeeklyJSON returns weekly personal digest JSON.
func BuildWeeklyJSON(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, periodKey string) (json.RawMessage, error) {
	if strings.TrimSpace(periodKey) == "" {
		key, _, _, err := PreviousCompleteISOWeek(time.Now().UTC())
		if err != nil {
			return nil, ErrInvalidPeriod
		}
		periodKey = key
	}
	start, end, err := weekBoundsForPeriodKey(periodKey)
	if err != nil {
		return nil, ErrInvalidPeriod
	}

	agg, err := monthlyrecap.BuildPeriodAggregate(ctx, pool, userID, start, end, weekLimits)
	if err != nil {
		return nil, err
	}
	if agg.TotalRated == 0 {
		return nil, ErrNotFound
	}

	vsTotal, vsAvg, err := monthlyrecap.VsPreviousWeek(ctx, pool, userID, start, agg.TotalRated, agg.AverageRating)
	if err != nil {
		return nil, err
	}

	slugs := make([]string, 0, len(agg.CollectionDeltas))
	for _, c := range agg.CollectionDeltas {
		slugs = append(slugs, c.CollectionSlug)
	}
	totals, err := collectionFilmTotals(ctx, pool, slugs)
	if err != nil {
		return nil, err
	}

	ffCtx := monthlyrecap.BuildDigestContextForWeek(
		userID, periodKey,
		agg.TotalRated, agg.Ratings,
		agg.GenreBreakdown, agg.DecadeBreakdown, agg.MarathonsUnlocked, agg.CollectionDeltas,
		agg.NewCountriesCount, agg.StreakBestInPeriod, totals,
	)
	funFacts := monthlyrecap.BuildFunFacts(ffCtx)

	base := aggregateToRecapResponse(agg, vsTotal, vsAvg, funFacts)
	allFilms := agg.AllFilmsSorted
	if allFilms == nil {
		allFilms = []monthlyrecap.TopFilm{}
	}

	resp := weeklyDigestResponse{
		Response:    base,
		Period:      "week",
		PeriodKey:   periodKey,
		PeriodLabel: formatWeekPeriodLabel(start, end),
		AllFilms:    allFilms,
		Friends:     nil,
		Controversy: nil,
	}
	if friends, err := buildFriendsSection(ctx, pool, userID, start, end); err != nil {
		return nil, err
	} else if friends != nil {
		resp.Friends = friends
	}
	if data, err := controversy.ControversyInsightForDigest(ctx, pool, userID, end); err != nil {
		return nil, err
	} else if data != nil {
		resp.Controversy = &controversyInsight{
			FilmTitle:     data.FilmTitle,
			FriendDisplay: data.FriendDisplay,
			Spread:        data.Spread,
			AnchorFilmID:  data.AnchorFilmID,
		}
	}
	return json.Marshal(resp)
}

// BuildLatestWeeklyJSON is GET /api/me/digest/week/latest.
func BuildLatestWeeklyJSON(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (json.RawMessage, error) {
	return BuildWeeklyJSON(ctx, pool, userID, "")
}

func aggregateToRecapResponse(agg monthlyrecap.PeriodAggregate, vsTotal *int, vsAvg *float64, funFacts []string) monthlyrecap.Response {
	r := monthlyrecap.Response{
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
	normalizeRecapSlices(&r)
	return r
}

func normalizeRecapSlices(r *monthlyrecap.Response) {
	if r.TopFilms == nil {
		r.TopFilms = []monthlyrecap.TopFilm{}
	}
	if r.NewStamps == nil {
		r.NewStamps = []monthlyrecap.Stamp{}
	}
	if r.MarathonsUnlocked == nil {
		r.MarathonsUnlocked = []monthlyrecap.Marathon{}
	}
	if r.GenreBreakdown == nil {
		r.GenreBreakdown = []monthlyrecap.DistributionItem{}
	}
	if r.DecadeBreakdown == nil {
		r.DecadeBreakdown = []monthlyrecap.DecadeItem{}
	}
	if r.DirectorBreakdown == nil {
		r.DirectorBreakdown = []monthlyrecap.DirectorItem{}
	}
	if r.FranchiseBreakdown == nil {
		r.FranchiseBreakdown = []monthlyrecap.FranchiseItem{}
	}
	if r.ActorBreakdown == nil {
		r.ActorBreakdown = []monthlyrecap.ActorItem{}
	}
	if r.CollectionDeltas == nil {
		r.CollectionDeltas = []monthlyrecap.CollectionDeltaItem{}
	}
	if r.AchievementsUnlocked == nil {
		r.AchievementsUnlocked = []monthlyrecap.AchievementItem{}
	}
	if r.FunFacts == nil {
		r.FunFacts = []string{}
	}
}

func collectionFilmTotals(ctx context.Context, pool *pgxpool.Pool, slugs []string) (map[string]int, error) {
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
