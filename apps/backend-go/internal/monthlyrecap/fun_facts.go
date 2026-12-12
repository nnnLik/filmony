package monthlyrecap

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strconv"

	"github.com/google/uuid"
)

type funFactItem struct {
	ruleID string
	text   string
	score  float64
}

// DigestBuildContext inputs for fun-fact rules (weekly or monthly).
type DigestBuildContext struct {
	UserID         uuid.UUID
	Period         string // "week" or "month"
	PeriodKey      string
	TotalRated     int
	Ratings        []float64
	GenreBreakdown []struct {
		Label string
		Count int
	}
	DecadeBreakdown  []struct{ DecadeStart, Count int }
	MarathonLabels   []string
	CollectionDeltas []struct {
		Slug, Title string
		FilmsRated  int
		TotalFilms  *int
	}
	NewCountriesCount  int
	StreakBestInPeriod int
}

var digestWeeklyMicrofun = []string{
	"Неделя как неделя — только с оценками",
	"Pepe одобряет этот ритм просмотров",
	"Семь дней — семь поводов открыть Filmony",
	"Маленький отрезок, большая статистика",
	"Неделя прошла, popcorn statistics остались",
	"Три фильма за неделю — уже социальная жизнь",
}

var digestMonthlyMicrofun = []string{
	"Месяц как месяц — только с оценками",
	"Pepe подводит итоги: не всё так плохо",
	"Календарь перевернулся — статистика осталась",
	"Тридцать дней пролетели, оценки остались",
	"Месячный отчёт готов. Pepe кивает",
	"Итоги месяца: цифры не врут",
}

func deterministicIndex(seed string, modulo int) int {
	if modulo <= 0 {
		return 0
	}
	digest := sha256.Sum256([]byte(seed))
	// first 16 hex chars → uint64, same as Python int(digest[:16], 16)
	n, err := parseHexUint64(hex.EncodeToString(digest[:8]))
	if err != nil {
		return 0
	}
	return int(n % uint64(modulo))
}

func parseHexUint64(s string) (uint64, error) {
	return strconv.ParseUint(s, 16, 64)
}

func periodScope(period string) string {
	if period == "week" {
		return "недели"
	}
	return "месяца"
}

func buildDigestContextForMonth(
	userID uuid.UUID,
	year, month int,
	totalRated int,
	ratings []float64,
	genre []DistributionItem,
	decade []DecadeItem,
	marathons []Marathon,
	collections []CollectionDeltaItem,
	newCountries, streakBest int,
	collectionTotals map[string]int,
) DigestBuildContext {
	ctx := DigestBuildContext{
		UserID:             userID,
		Period:             "month",
		PeriodKey:          fmt.Sprintf("%d-%02d", year, month),
		TotalRated:         totalRated,
		Ratings:            ratings,
		NewCountriesCount:  newCountries,
		StreakBestInPeriod: streakBest,
	}
	for _, g := range genre {
		ctx.GenreBreakdown = append(ctx.GenreBreakdown, struct {
			Label string
			Count int
		}{g.Label, g.Count})
	}
	for _, d := range decade {
		ctx.DecadeBreakdown = append(ctx.DecadeBreakdown, struct{ DecadeStart, Count int }{d.DecadeStart, d.Count})
	}
	for _, m := range marathons {
		ctx.MarathonLabels = append(ctx.MarathonLabels, m.Label)
	}
	for _, c := range collections {
		var total *int
		if t, ok := collectionTotals[c.CollectionSlug]; ok {
			tc := t
			total = &tc
		}
		ctx.CollectionDeltas = append(ctx.CollectionDeltas, struct {
			Slug, Title string
			FilmsRated  int
			TotalFilms  *int
		}{c.CollectionSlug, c.Title, c.FilmsRatedInPeriod, total})
	}
	return ctx
}

// BuildDigestContextForWeek builds fun-fact context for a weekly digest.
func BuildDigestContextForWeek(
	userID uuid.UUID,
	periodKey string,
	totalRated int,
	ratings []float64,
	genre []DistributionItem,
	decade []DecadeItem,
	marathons []Marathon,
	collections []CollectionDeltaItem,
	newCountries, streakBest int,
	collectionTotals map[string]int,
) DigestBuildContext {
	ctx := DigestBuildContext{
		UserID:             userID,
		Period:             "week",
		PeriodKey:          periodKey,
		TotalRated:         totalRated,
		Ratings:            ratings,
		NewCountriesCount:  newCountries,
		StreakBestInPeriod: streakBest,
	}
	for _, g := range genre {
		ctx.GenreBreakdown = append(ctx.GenreBreakdown, struct {
			Label string
			Count int
		}{g.Label, g.Count})
	}
	for _, d := range decade {
		ctx.DecadeBreakdown = append(ctx.DecadeBreakdown, struct{ DecadeStart, Count int }{d.DecadeStart, d.Count})
	}
	for _, m := range marathons {
		ctx.MarathonLabels = append(ctx.MarathonLabels, m.Label)
	}
	for _, c := range collections {
		var total *int
		if t, ok := collectionTotals[c.CollectionSlug]; ok {
			tc := t
			total = &tc
		}
		ctx.CollectionDeltas = append(ctx.CollectionDeltas, struct {
			Slug, Title string
			FilmsRated  int
			TotalFilms  *int
		}{c.CollectionSlug, c.Title, c.FilmsRatedInPeriod, total})
	}
	return ctx
}

// BuildFunFacts runs insight rules plus microfun fallback (parity with Python).
func BuildFunFacts(ctx DigestBuildContext) []string {
	topK := 3
	if ctx.Period == "month" {
		topK = 5
	}
	items := collectRuleItems(ctx)
	items = applyMicrofunFallback(ctx, items)
	selected := selectTopKFunFacts(ctx, items, topK)
	out := make([]string, 0, len(selected))
	for _, it := range selected {
		out = append(out, it.text)
	}
	return out
}

func collectRuleItems(ctx DigestBuildContext) []funFactItem {
	var items []funFactItem
	if it := tryGenreDominance(ctx); it != nil {
		items = append(items, *it)
	}
	if it := tryRatingAllHigh(ctx); it != nil {
		items = append(items, *it)
	}
	if it := tryRatingWideSpread(ctx); it != nil {
		items = append(items, *it)
	}
	if it := tryEraSkew(ctx); it != nil {
		items = append(items, *it)
	}
	if it := tryCollectionSprint(ctx); it != nil {
		items = append(items, *it)
	}
	if it := tryMarathonComplete(ctx); it != nil {
		items = append(items, *it)
	}
	if it := tryNewCountryBurst(ctx); it != nil {
		items = append(items, *it)
	}
	if it := tryStreakRecord(ctx); it != nil {
		items = append(items, *it)
	}
	return items
}

func tryGenreDominance(ctx DigestBuildContext) *funFactItem {
	if ctx.TotalRated <= 0 || len(ctx.GenreBreakdown) == 0 {
		return nil
	}
	genre, count := ctx.GenreBreakdown[0].Label, ctx.GenreBreakdown[0].Count
	for _, g := range ctx.GenreBreakdown[1:] {
		if g.Count > count {
			genre, count = g.Label, g.Count
		}
	}
	pct := int(math.Round(float64(count*100) / float64(ctx.TotalRated)))
	if pct < 60 {
		return nil
	}
	return &funFactItem{"genre_dominance", fmt.Sprintf("%s — %d%% %s", genre, pct, periodScope(ctx.Period)), float64(pct)}
}

func tryRatingAllHigh(ctx DigestBuildContext) *funFactItem {
	if len(ctx.Ratings) == 0 {
		return nil
	}
	for _, r := range ctx.Ratings {
		if r < 8 {
			return nil
		}
	}
	return &funFactItem{"rating_all_high", "Без разочарований", 80}
}

func tryRatingWideSpread(ctx DigestBuildContext) *funFactItem {
	if len(ctx.Ratings) < 2 {
		return nil
	}
	minR, maxR := ctx.Ratings[0], ctx.Ratings[0]
	for _, r := range ctx.Ratings[1:] {
		if r < minR {
			minR = r
		}
		if r > maxR {
			maxR = r
		}
	}
	spread := maxR - minR
	if spread < 4 {
		return nil
	}
	return &funFactItem{"rating_wide_spread", fmt.Sprintf("Разброс вкуса %s–%s", ratingLabel(minR), ratingLabel(maxR)), spread * 10}
}

func ratingLabel(r float64) string {
	if r == math.Trunc(r) {
		return fmt.Sprintf("%d", int(r))
	}
	return fmt.Sprintf("%g", r)
}

func tryEraSkew(ctx DigestBuildContext) *funFactItem {
	if ctx.TotalRated <= 0 || len(ctx.DecadeBreakdown) == 0 {
		return nil
	}
	decade, count := ctx.DecadeBreakdown[0].DecadeStart, ctx.DecadeBreakdown[0].Count
	for _, d := range ctx.DecadeBreakdown[1:] {
		if d.Count > count {
			decade, count = d.DecadeStart, d.Count
		}
	}
	pct := int(math.Round(float64(count*100) / float64(ctx.TotalRated)))
	if pct < 50 {
		return nil
	}
	return &funFactItem{"era_skew", fmt.Sprintf("Одержим %d-ми", decade), float64(pct)}
}

func tryCollectionSprint(ctx DigestBuildContext) *funFactItem {
	var best *funFactItem
	for _, c := range ctx.CollectionDeltas {
		if c.TotalFilms == nil || *c.TotalFilms <= 0 {
			continue
		}
		pct := float64(c.FilmsRated*100) / float64(*c.TotalFilms)
		if pct < 10 {
			continue
		}
		cand := funFactItem{"collection_sprint", fmt.Sprintf("Прокачал %s", c.Title), pct}
		if best == nil || cand.score > best.score {
			best = &cand
		}
	}
	return best
}

func tryMarathonComplete(ctx DigestBuildContext) *funFactItem {
	if len(ctx.MarathonLabels) == 0 {
		return nil
	}
	return &funFactItem{"marathon_complete", fmt.Sprintf("Закрыл марафон %s", ctx.MarathonLabels[0]), 70}
}

func tryNewCountryBurst(ctx DigestBuildContext) *funFactItem {
	if ctx.NewCountriesCount < 3 {
		return nil
	}
	return &funFactItem{"new_country_burst", fmt.Sprintf("%d новых стран", ctx.NewCountriesCount), float64(ctx.NewCountriesCount * 15)}
}

func tryStreakRecord(ctx DigestBuildContext) *funFactItem {
	if ctx.StreakBestInPeriod < 7 {
		return nil
	}
	return &funFactItem{"streak_record", fmt.Sprintf("Рекорд серии: %d", ctx.StreakBestInPeriod), float64(ctx.StreakBestInPeriod * 5)}
}

func applyMicrofunFallback(ctx DigestBuildContext, items []funFactItem) []funFactItem {
	if len(items) >= 2 {
		return items
	}
	pool := digestMonthlyMicrofun
	if ctx.Period == "week" {
		pool = digestWeeklyMicrofun
	}
	if len(pool) == 0 {
		return items
	}
	result := append([]funFactItem(nil), items...)
	fallbackIndex := 0
	for len(result) < 2 {
		seed := fmt.Sprintf("%s%s%s%d", ctx.UserID, ctx.PeriodKey, "microfun", fallbackIndex)
		index := deterministicIndex(seed, len(pool))
		text := pool[index]
		dup := false
		for _, it := range result {
			if it.ruleID == "microfun_fallback" && it.text == text {
				dup = true
				break
			}
		}
		if !dup {
			result = append(result, funFactItem{"microfun_fallback", text, 1})
		}
		fallbackIndex++
		if fallbackIndex > len(pool)*2 {
			break
		}
	}
	return result
}

func selectTopKFunFacts(ctx DigestBuildContext, items []funFactItem, topK int) []funFactItem {
	if topK <= 0 {
		return nil
	}
	unique := map[string]funFactItem{}
	for _, item := range items {
		key := item.ruleID
		if item.ruleID == "microfun_fallback" {
			key = item.ruleID + ":" + item.text
		}
		if ex, ok := unique[key]; !ok || item.score > ex.score {
			unique[key] = item
		}
	}
	ranked := make([]funFactItem, 0, len(unique))
	for _, it := range unique {
		ranked = append(ranked, it)
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		di := deterministicIndex(fmt.Sprintf("%s%s%s", ctx.UserID, ctx.PeriodKey, ranked[i].ruleID), 10000)
		dj := deterministicIndex(fmt.Sprintf("%s%s%s", ctx.UserID, ctx.PeriodKey, ranked[j].ruleID), 10000)
		if di != dj {
			return di < dj
		}
		return ranked[i].ruleID < ranked[j].ruleID
	})
	if len(ranked) > topK {
		ranked = ranked[:topK]
	}
	return ranked
}
