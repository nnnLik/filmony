package profile

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/filmony/filmony/backend-go/internal/franchises"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type directorCount struct {
	name, poster string
	count        int
}

// CardStats aggregates profile stats for a user.
func CardStats(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, activityCategoryID *int) (CardStatsResponse, error) {
	if activityCategoryID != nil {
		ok, err := categoryOwned(ctx, pool, userID, *activityCategoryID)
		if err != nil {
			return CardStatsResponse{}, err
		}
		if !ok {
			return CardStatsResponse{}, ErrInvalidCategoryFilter
		}
	}
	today := time.Now().UTC()
	activityEnd := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	insightStart := activityEnd.AddDate(0, 0, -(activityInsightWindowDays - 1))
	heatmapStart, heatmapEnd := heatmapDateWindow(today)

	const q = `
SELECT uc.id, uc.film_id, uc.rating, uc.company, uc.mood_after, uc.completed_at, uc.created_at,
       f.title, f.year, f.poster_url, f.genres, f.rating_kinopoisk, f.rating_imdb,
       f.primary_director_kinopoisk_id, f.primary_director_name, f.primary_director_poster_url,
       f.franchise_key, c.id AS shelf_id, c.name AS shelf_name
FROM user_card uc
JOIN film f ON f.id = uc.film_id
LEFT JOIN user_card_category c ON c.id = uc.user_card_category_id AND c.user_id = uc.user_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE`
	rows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return CardStatsResponse{}, err
	}
	defer rows.Close()

	var (
		movies          []movieItem
		contrastRows    []contrastRow
		ratingCounts    = map[int]int{}
		ratingSum       float64
		yearCounts      = map[int]int{}
		ratedYearCounts = map[int]int{}
		companyCounts   = map[string]int{}
		moodCounts      = map[string]int{}
		categoryCounts  = map[int]int{}
		categoryNames   = map[int]string{}
		nullCategory    int
		genreCounts     = map[string]int{}
		directorCounts  = map[int]directorCount{}
		franchiseCounts = map[string]int{}
	)

	scanRows := func() error {
		for rows.Next() {
			var (
				cardID             int
				filmID             int
				rating             float64
				company, mood      string
				completedAt        *time.Time
				created            time.Time
				title              string
				year               *int
				poster             *string
				genres             []string
				rk, ri             *float64
				dirKp              *int
				dirName            *string
				dirPoster          *string
				frKey              *string
				shelfID            *int
				shelfName          *string
			)
			if err := rows.Scan(
				&cardID, &filmID, &rating, &company, &mood, &completedAt, &created,
				&title, &year, &poster, &genres, &rk, &ri, &dirKp, &dirName, &dirPoster, &frKey, &shelfID, &shelfName,
			); err != nil {
				return err
			}
			ratingSum += rating
			bucket := int(math.Max(1, math.Min(10, math.Floor(rating+0.5))))
			ratingCounts[bucket]++
			if year != nil {
				yearCounts[*year]++
			}
			for _, g := range genres {
				g = strings.TrimSpace(g)
				if g != "" {
					genreCounts[g]++
				}
			}
			if dirKp != nil {
				id := *dirKp
				name := fmt.Sprintf("Режиссёр #%d", id)
				if dirName != nil && *dirName != "" {
					name = *dirName
				}
				cur := directorCounts[id]
				if cur.name == "" {
					cur.name = name
				}
				if cur.poster == "" && dirPoster != nil {
					cur.poster = *dirPoster
				}
				cur.count++
				directorCounts[id] = cur
			}
			if frKey != nil && *frKey != "" {
				franchiseCounts[*frKey]++
			}
			ratedAt := created
			if completedAt != nil {
				ratedAt = *completedAt
			}
			ratedYearCounts[ratedAt.Year()]++
			companyCounts[company]++
			moodCounts[mood]++
			if shelfID != nil {
				categoryCounts[*shelfID]++
				if shelfName != nil {
					categoryNames[*shelfID] = *shelfName
				}
			} else {
				nullCategory++
			}
			movies = append(movies, movieItem{cardID: cardID, filmID: filmID, title: title, year: year, poster: poster, rating: rating})
			contrastRows = append(contrastRows, contrastRow{
				userRating: rating, ratingKinopoisk: rk, ratingIMDB: ri, filmID: filmID, filmTitle: title, cardID: cardID,
			})
		}
		return rows.Err()
	}
	if err := scanRows(); err != nil {
		return CardStatsResponse{}, err
	}
	total := len(movies)
	avg := 0.0
	if total > 0 {
		avg = round1(ratingSum / float64(total))
	}

	tagRows, err := pool.Query(ctx, `
SELECT t.tag, COUNT(*)::int, AVG(uc.rating)
FROM card_tag t
JOIN user_card uc ON uc.id = t.card_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
GROUP BY t.tag
ORDER BY COUNT(*) DESC, t.tag ASC
LIMIT 10`, userID)
	if err != nil {
		return CardStatsResponse{}, err
	}
	defer tagRows.Close()
	var popular []TagBucket
	var tagTaste []TagTasteBucket
	for tagRows.Next() {
		var tag string
		var count int
		var avgTag float64
		if err := tagRows.Scan(&tag, &count, &avgTag); err != nil {
			return CardStatsResponse{}, err
		}
		popular = append(popular, TagBucket{Tag: tag, Count: count})
		tagTaste = append(tagTaste, TagTasteBucket{Tag: tag, Count: count, AverageRating: round1(avgTag)})
	}

	actorDist, err := loadActorDistribution(ctx, pool, userID)
	if err != nil {
		return CardStatsResponse{}, err
	}

	insightDist, err := loadActivityDistribution(ctx, pool, userID, insightStart, activityEnd, activityCategoryID)
	if err != nil {
		return CardStatsResponse{}, err
	}
	activityTotal180 := 0
	for _, d := range insightDist {
		activityTotal180 += d.Count
	}
	var heatmapDist []ActivityDayCount
	for _, d := range insightDist {
		day, _ := time.Parse("2006-01-02", d.Date)
		if !day.Before(heatmapStart) {
			heatmapDist = append(heatmapDist, d)
		}
	}
	if heatmapDist == nil {
		heatmapDist = []ActivityDayCount{}
	}

	social, err := SocialInsights(ctx, pool, userID)
	if err != nil {
		return CardStatsResponse{}, err
	}

	watchWith := sortedValueBuckets(companyCounts)
	moodAfter := sortedValueBuckets(moodCounts)
	catDist := buildCategoryDist(categoryCounts, categoryNames, nullCategory)
	genreDist := sortedGenreBuckets(genreCounts)
	dirDist := sortedDirectorBuckets(directorCounts)
	frDist, err := franchiseBuckets(ctx, pool, franchiseCounts)
	if err != nil {
		return CardStatsResponse{}, err
	}

	top, worst := topWorstMovies(movies)
	insights := buildInsights(activityTotal180, watchWith, moodAfter, tagTaste, dirDist, actorDist, frDist)

	return CardStatsResponse{
		TotalMovies:           total,
		AverageRating:         avg,
		RatingDistribution:    ratingBuckets(ratingCounts),
		YearDistribution:      yearBuckets(yearCounts, true),
		RatedYearDistribution: yearBuckets(ratedYearCounts, true),
		PopularTags:           orEmptyTags(popular),
		TagTaste:              orEmptyTagTaste(tagTaste),
		Insights:              insights,
		WatchWithDistribution: watchWith,
		MoodAfterDistribution: moodAfter,
		CategoryDistribution:  catDist,
		GenreDistribution:     genreDist,
		DirectorDistribution:  dirDist,
		ActorDistribution:     actorDist,
		FranchiseDistribution: frDist,
		TopMovies:             top,
		WorstMovies:           worst,
		ActivityDistribution:  heatmapDist,
		ActivityStart:         formatDate(heatmapStart),
		ActivityEnd:           formatDate(heatmapEnd),
		RatingContrast:        computeRatingContrast(contrastRows),
		Social:                social,
	}, nil
}

func loadActorDistribution(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]ActorBucket, error) {
	const q = `
SELECT p.kinopoisk_id, p.name, p.poster_url, COUNT(*)::int
FROM user_card uc
JOIN film_actor fa ON fa.film_id = uc.film_id
JOIN person p ON p.id = fa.person_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL
GROUP BY p.kinopoisk_id, p.name, p.poster_url
ORDER BY COUNT(*) DESC, p.name, p.kinopoisk_id
LIMIT 20`
	rows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActorBucket
	for rows.Next() {
		var a ActorBucket
		if err := rows.Scan(&a.KinopoiskID, &a.Name, &a.PosterURL, &a.Count); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []ActorBucket{}
	}
	return out, rows.Err()
}

func ratingBuckets(counts map[int]int) []RatingBucket {
	var out []RatingBucket
	for score := 1; score <= 10; score++ {
		if c := counts[score]; c > 0 {
			out = append(out, RatingBucket{Rating: score, Count: c})
		}
	}
	if out == nil {
		out = []RatingBucket{}
	}
	return out
}

func yearBuckets(counts map[int]int, desc bool) []YearBucket {
	type pair struct {
		year, count int
	}
	var items []pair
	for y, c := range counts {
		items = append(items, pair{y, c})
	}
	sort.Slice(items, func(i, j int) bool {
		if desc {
			return items[i].year > items[j].year
		}
		return items[i].year < items[j].year
	})
	out := make([]YearBucket, 0, len(items))
	for _, it := range items {
		out = append(out, YearBucket{Year: it.year, Count: it.count})
	}
	return out
}

func sortedValueBuckets(counts map[string]int) []ValueBucket {
	type pair struct {
		value string
		count int
	}
	var items []pair
	for v, c := range counts {
		items = append(items, pair{v, c})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].value < items[j].value
	})
	out := make([]ValueBucket, 0, len(items))
	for _, it := range items {
		out = append(out, ValueBucket{Value: it.value, Count: it.count})
	}
	return out
}

func sortedGenreBuckets(counts map[string]int) []GenreBucket {
	type pair struct {
		genre string
		count int
	}
	var items []pair
	for g, c := range counts {
		items = append(items, pair{g, c})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].genre < items[j].genre
	})
	out := make([]GenreBucket, 0, len(items))
	for _, it := range items {
		out = append(out, GenreBucket{Genre: it.genre, Count: it.count})
	}
	if out == nil {
		out = []GenreBucket{}
	}
	return out
}

func sortedDirectorBuckets(counts map[int]directorCount) []DirectorBucket {
	type pair struct {
		id     int
		name   string
		poster *string
		count  int
	}
	var items []pair
	for id, v := range counts {
		var poster *string
		if v.poster != "" {
			p := v.poster
			poster = &p
		}
		items = append(items, pair{id: id, name: v.name, poster: poster, count: v.count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].name < items[j].name
	})
	if len(items) > 20 {
		items = items[:20]
	}
	out := make([]DirectorBucket, 0, len(items))
	for _, it := range items {
		out = append(out, DirectorBucket{KinopoiskID: it.id, Name: it.name, PosterURL: it.poster, Count: it.count})
	}
	if out == nil {
		out = []DirectorBucket{}
	}
	return out
}

func franchiseBuckets(ctx context.Context, pool *pgxpool.Pool, counts map[string]int) ([]FranchiseBucket, error) {
	type pair struct {
		key   string
		count int
	}
	var items []pair
	for k, c := range counts {
		items = append(items, pair{k, c})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].key < items[j].key
	})
	out := make([]FranchiseBucket, 0, len(items))
	for _, it := range items {
		label, err := franchises.ResolveLabel(ctx, pool, it.key)
		if err != nil {
			return nil, err
		}
		if label == "" {
			label = it.key
		}
		out = append(out, FranchiseBucket{FranchiseKey: it.key, Label: label, Count: it.count})
	}
	if out == nil {
		out = []FranchiseBucket{}
	}
	return out, nil
}

func buildCategoryDist(counts map[int]int, names map[int]string, nullCount int) []CategoryDistribution {
	type pair struct {
		id    *int
		name  string
		count int
	}
	var items []pair
	if nullCount > 0 {
		items = append(items, pair{nil, uncategorizedShelfName, nullCount})
	}
	for id, c := range counts {
		idCopy := id
		name := names[id]
		if name == "" {
			name = uncategorizedShelfName
		}
		items = append(items, pair{&idCopy, name, c})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].name < items[j].name
	})
	out := make([]CategoryDistribution, 0, len(items))
	for _, it := range items {
		out = append(out, CategoryDistribution{CategoryID: it.id, Name: it.name, Count: it.count})
	}
	return out
}

type movieItem struct {
	cardID int
	filmID int
	title  string
	year   *int
	poster *string
	rating float64
}

func topWorstMovies(movies []movieItem) ([]StatsMovieItem, []StatsMovieItem) {
	if len(movies) == 0 {
		return []StatsMovieItem{}, []StatsMovieItem{}
	}
	cp := append([]movieItem(nil), movies...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].rating != cp[j].rating {
			return cp[i].rating > cp[j].rating
		}
		return cp[i].cardID > cp[j].cardID
	})
	topN := min(5, len(cp))
	top := make([]StatsMovieItem, 0, topN)
	for i := 0; i < topN; i++ {
		top = append(top, movieToStats(cp[i]))
	}
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].rating != cp[j].rating {
			return cp[i].rating < cp[j].rating
		}
		return cp[i].cardID < cp[j].cardID
	})
	worstN := min(5, len(cp))
	worst := make([]StatsMovieItem, 0, worstN)
	for i := 0; i < worstN; i++ {
		worst = append(worst, movieToStats(cp[i]))
	}
	return top, worst
}

func movieToStats(m movieItem) StatsMovieItem {
	return StatsMovieItem{
		CardID: m.cardID, FilmID: m.filmID, FilmTitle: m.title, FilmYear: m.year, FilmPosterURL: m.poster, Rating: m.rating,
	}
}

func buildInsights(activityTotal int, watchWith, moodAfter []ValueBucket, tagTaste []TagTasteBucket, dirs []DirectorBucket, actors []ActorBucket, fr []FranchiseBucket) ProfileInsights {
	ins := ProfileInsights{ActivityTotal180d: activityTotal}
	if len(watchWith) > 0 {
		ins.DominantCompany = &watchWith[0].Value
	}
	if len(moodAfter) > 0 {
		ins.DominantMoodAfter = &moodAfter[0].Value
	}
	if len(tagTaste) > 0 {
		ins.TopTag = &tagTaste[0].Tag
	}
	if len(dirs) > 0 {
		ins.TopDirectorKinopoiskID = &dirs[0].KinopoiskID
		ins.TopDirectorName = &dirs[0].Name
		ins.TopDirectorCount = dirs[0].Count
	}
	if len(actors) > 0 {
		ins.TopActorKinopoiskID = &actors[0].KinopoiskID
		ins.TopActorName = &actors[0].Name
		ins.TopActorCount = actors[0].Count
	}
	if len(fr) > 0 {
		ins.TopFranchiseKey = &fr[0].FranchiseKey
		ins.TopFranchiseLabel = &fr[0].Label
		ins.TopFranchiseCount = fr[0].Count
	}
	return ins
}

func orEmptyTags(v []TagBucket) []TagBucket {
	if v == nil {
		return []TagBucket{}
	}
	return v
}

func orEmptyTagTaste(v []TagTasteBucket) []TagTasteBucket {
	if v == nil {
		return []TagTasteBucket{}
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
