package personaldigest

import (
	"context"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

const (
	minCandidateScore    = 40.0
	maxCandidatePoolSize = 30
	snippetMaxLen        = 120
)

var inlineTokenRE = regexp.MustCompile(`⟦[^⟧]+⟧`)

type digestCandidateKind string

const (
	digestKindNewUserCard           digestCandidateKind = "new_user_card"
	digestKindNewFeedPost           digestCandidateKind = "new_feed_post"
	digestKindHighRatingCard        digestCandidateKind = "high_rating_card"
	digestKindAuthorActivitySummary digestCandidateKind = "author_activity_summary"
)

type digestCandidate struct {
	kind              digestCandidateKind
	authorUserID      uuid.UUID
	authorDisplay     string
	score             float64
	occurredAt        time.Time
	lineHTML          string
	entityKey         string
	cardID            *int
	feedPostID        *int
	filmTitle         *string
	filmYear          *int
	filmGenres        []string
	filmCountries     []string
	primaryDirector   *string
	tags              []string
	rating            *float64
	isFavorite        bool
	moodAfter         *string
	postSnippet       *string
	activityCardCount *int
	activityPostCount *int
}

func ensureNaiveUTC(ts time.Time) time.Time {
	return ts.UTC()
}

func formatActorDisplay(username, displayName, firstName, lastName, profileSlug *string) string {
	if displayName != nil && strings.TrimSpace(*displayName) != "" {
		return strings.TrimSpace(*displayName)
	}
	var parts []string
	if firstName != nil && *firstName != "" {
		parts = append(parts, *firstName)
	}
	if lastName != nil && *lastName != "" {
		parts = append(parts, *lastName)
	}
	if joined := strings.TrimSpace(strings.Join(parts, " ")); joined != "" {
		return joined
	}
	if username != nil && strings.TrimSpace(*username) != "" {
		return strings.TrimSpace(*username)
	}
	if profileSlug != nil && *profileSlug != "" {
		return *profileSlug
	}
	return "Пользователь"
}

func cardTitle(filmTitle, displayTitle *string) string {
	if filmTitle != nil && strings.TrimSpace(*filmTitle) != "" {
		return strings.TrimSpace(*filmTitle)
	}
	if displayTitle != nil && strings.TrimSpace(*displayTitle) != "" {
		return strings.TrimSpace(*displayTitle)
	}
	return "Карточка"
}

func snippetFromBody(body string, maxLen int) string {
	raw := inlineTokenRE.ReplaceAllString(body, " ")
	raw = strings.Join(strings.Fields(raw), " ")
	raw = strings.TrimSpace(raw)
	if len(raw) <= maxLen {
		return raw
	}
	return raw[:maxLen-1] + "…"
}

func freshnessBonus(occurredAt, windowEnd time.Time) float64 {
	occurredAt = ensureNaiveUTC(occurredAt)
	windowEnd = ensureNaiveUTC(windowEnd)
	ageHours := math.Max(0, windowEnd.Sub(occurredAt).Hours())
	return math.Max(0, 24.0-ageHours)
}

// collectSubscribedActivityDigestCandidates loads scored digest candidates for followed users.
func collectSubscribedActivityDigestCandidates(
	ctx context.Context,
	pool *pgxpool.Pool,
	followingUserIDs []uuid.UUID,
	windowStart, windowEnd time.Time,
) ([]digestCandidate, error) {
	if len(followingUserIDs) == 0 {
		return nil, nil
	}
	windowStart = ensureNaiveUTC(windowStart)
	windowEnd = ensureNaiveUTC(windowEnd)

	cardRows, err := loadCardRows(ctx, pool, followingUserIDs, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	postRows, err := loadPostRows(ctx, pool, followingUserIDs, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}

	cardIDs := make([]int, 0, len(cardRows))
	for _, row := range cardRows {
		cardIDs = append(cardIDs, row.cardID)
	}
	tagsByCard, err := loadTagsByCardID(ctx, pool, cardIDs)
	if err != nil {
		return nil, err
	}

	var candidates []digestCandidate
	authorCardCounts := map[uuid.UUID]int{}
	authorPostCounts := map[uuid.UUID]int{}

	appendCardCandidates(&candidates, authorCardCounts, cardRows, tagsByCard, windowEnd)
	appendPostCandidates(&candidates, authorPostCounts, postRows, windowEnd)
	appendAuthorSummaryCandidates(ctx, pool, &candidates, authorCardCounts, authorPostCounts, windowEnd)

	filtered := make([]digestCandidate, 0, len(candidates))
	for _, c := range candidates {
		if c.score >= minCandidateScore {
			filtered = append(filtered, c)
		}
	}
	sortCandidatesDesc(filtered)
	if len(filtered) > maxCandidatePoolSize {
		filtered = filtered[:maxCandidatePoolSize]
	}
	return filtered, nil
}

type cardDigestRow struct {
	cardID              int
	userID              uuid.UUID
	username            *string
	displayName         *string
	firstName           *string
	lastName            *string
	profileSlug         string
	rating              float64
	isFavorite          bool
	moodAfter           string
	createdAt           time.Time
	displayTitle        *string
	filmTitle           *string
	filmYear            *int
	genres              []string
	countries           []string
	primaryDirectorName *string
}

type postDigestRow struct {
	postID      int
	userID      uuid.UUID
	body        string
	createdAt   time.Time
	username    *string
	displayName *string
	firstName   *string
	lastName    *string
	profileSlug string
}

func loadCardRows(ctx context.Context, pool *pgxpool.Pool, following []uuid.UUID, windowStart, windowEnd time.Time) ([]cardDigestRow, error) {
	sqlRows, err := db.New(pool).ListPersonalDigestCardRows(ctx, db.ListPersonalDigestCardRowsParams{
		Column1:     pgconv.UUIDs(following),
		CreatedAt:   pgtype.Timestamp{Time: windowStart, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: windowEnd, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]cardDigestRow, 0, len(sqlRows))
	for _, row := range sqlRows {
		created := row.CreatedAt.Time
		if !row.CreatedAt.Valid {
			created = time.Time{}
		}
		genres := filmjson.SliceFromJSON(row.Genres)
		countries := filmjson.SliceFromJSON(row.Countries)
		out = append(out, cardDigestRow{
			cardID: int(row.ID), userID: pgconv.FromUUID(row.UserID),
			username: pgconv.TextPtr(row.Username), displayName: pgconv.TextPtr(row.DisplayName),
			firstName: pgconv.TextPtr(row.FirstName), lastName: pgconv.TextPtr(row.LastName),
			profileSlug: row.ProfileSlug, rating: row.Rating, isFavorite: row.IsFavorite, moodAfter: row.MoodAfter,
			createdAt: created, displayTitle: pgconv.TextPtr(row.DisplayTitle), filmTitle: pgconv.TextPtr(row.Title),
			filmYear: pgconv.Int4Ptr(row.Year), genres: genres, countries: countries,
			primaryDirectorName: pgconv.TextPtr(row.PrimaryDirectorName),
		})
	}
	return out, nil
}

func loadPostRows(ctx context.Context, pool *pgxpool.Pool, following []uuid.UUID, windowStart, windowEnd time.Time) ([]postDigestRow, error) {
	sqlRows, err := db.New(pool).ListPersonalDigestFeedPostRows(ctx, db.ListPersonalDigestFeedPostRowsParams{
		Column1:     pgconv.UUIDs(following),
		CreatedAt:   pgtype.Timestamp{Time: windowStart, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: windowEnd, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]postDigestRow, 0, len(sqlRows))
	for _, row := range sqlRows {
		created := row.CreatedAt.Time
		if !row.CreatedAt.Valid {
			created = time.Time{}
		}
		out = append(out, postDigestRow{
			postID: int(row.ID), userID: pgconv.FromUUID(row.UserID), body: row.Body, createdAt: created,
			username: pgconv.TextPtr(row.Username), displayName: pgconv.TextPtr(row.DisplayName),
			firstName: pgconv.TextPtr(row.FirstName), lastName: pgconv.TextPtr(row.LastName), profileSlug: row.ProfileSlug,
		})
	}
	return out, nil
}

func loadTagsByCardID(ctx context.Context, pool *pgxpool.Pool, cardIDs []int) (map[int][]string, error) {
	if len(cardIDs) == 0 {
		return map[int][]string{}, nil
	}
	id32 := make([]int32, len(cardIDs))
	for i, id := range cardIDs {
		id32[i] = int32(id)
	}
	rows, err := db.New(pool).ListCardTagsByCardIDsOrdered(ctx, id32)
	if err != nil {
		return nil, err
	}
	out := map[int][]string{}
	for _, row := range rows {
		out[int(row.CardID)] = append(out[int(row.CardID)], strings.TrimSpace(row.Tag))
	}
	return out, nil
}

func appendCardCandidates(
	candidates *[]digestCandidate,
	authorCardCounts map[uuid.UUID]int,
	rows []cardDigestRow,
	tagsByCard map[int][]string,
	windowEnd time.Time,
) {
	for _, row := range rows {
		authorCardCounts[row.userID]++
		titleRaw := cardTitle(row.filmTitle, row.displayTitle)
		title := html.EscapeString(titleRaw)
		rating := row.rating
		display := html.EscapeString(formatActorDisplay(row.username, row.displayName, row.firstName, row.lastName, &row.profileSlug))
		freshness := freshnessBonus(row.createdAt, windowEnd)
		baseScore := 100.0 + freshness
		if rating >= 9.0 {
			baseScore += 25.0
		}
		if row.isFavorite {
			baseScore += 10.0
		}
		genres := make([]string, 0, len(row.genres))
		for _, g := range row.genres {
			if g != "" {
				genres = append(genres, g)
			}
		}
		countries := make([]string, 0, len(row.countries))
		for _, c := range row.countries {
			if c = strings.TrimSpace(c); c != "" {
				countries = append(countries, c)
			}
		}
		var directorName *string
		if row.primaryDirectorName != nil && strings.TrimSpace(*row.primaryDirectorName) != "" {
			s := strings.TrimSpace(*row.primaryDirectorName)
			directorName = &s
		}
		tags := tagsByCard[row.cardID]
		cardID := row.cardID
		ratingCopy := rating
		mood := row.moodAfter
		favSuffix := ""
		if row.isFavorite {
			favSuffix = " и добавил(а) её в любимое"
		}
		line := "<b>" + display + "</b> опубликовал(а) карточку «" + title + "» с оценкой " +
			formatRatingInt(rating) + favSuffix
		*candidates = append(*candidates, digestCandidate{
			kind:            digestKindNewUserCard,
			authorUserID:    row.userID,
			authorDisplay:   display,
			score:           baseScore,
			occurredAt:      row.createdAt,
			lineHTML:        line,
			entityKey:       "card:" + strconv.Itoa(cardID),
			cardID:          &cardID,
			filmTitle:       &titleRaw,
			filmYear:        row.filmYear,
			filmGenres:      genres,
			filmCountries:   countries,
			primaryDirector: directorName,
			tags:            tags,
			rating:          &ratingCopy,
			isFavorite:      row.isFavorite,
			moodAfter:       &mood,
		})
		if rating >= 9.0 {
			highLine := "<b>" + display + "</b> поставил(а) «" + title + "» очень высокую оценку — " +
				formatRatingInt(rating) + "/10"
			*candidates = append(*candidates, digestCandidate{
				kind:            digestKindHighRatingCard,
				authorUserID:    row.userID,
				authorDisplay:   display,
				score:           95.0 + freshness + (rating-9.0)*5.0,
				occurredAt:      row.createdAt,
				lineHTML:        highLine,
				entityKey:       "high:" + strconv.Itoa(cardID),
				cardID:          &cardID,
				filmTitle:       &titleRaw,
				filmYear:        row.filmYear,
				filmGenres:      genres,
				filmCountries:   countries,
				primaryDirector: directorName,
				tags:            tags,
				rating:          &ratingCopy,
				isFavorite:      row.isFavorite,
				moodAfter:       &mood,
			})
		}
	}
}

func appendPostCandidates(
	candidates *[]digestCandidate,
	authorPostCounts map[uuid.UUID]int,
	rows []postDigestRow,
	windowEnd time.Time,
) {
	for _, row := range rows {
		authorPostCounts[row.userID]++
		snippet := snippetFromBody(row.body, snippetMaxLen)
		if snippet == "" {
			continue
		}
		display := html.EscapeString(formatActorDisplay(row.username, row.displayName, row.firstName, row.lastName, &row.profileSlug))
		freshness := freshnessBonus(row.createdAt, windowEnd)
		snipLen := len(snippet)
		if snipLen > 80 {
			snipLen = 80
		}
		score := 90.0 + freshness + float64(snipLen)*0.1
		safeSnippet := html.EscapeString(snippet)
		postID := row.postID
		snipCopy := snippet
		*candidates = append(*candidates, digestCandidate{
			kind:          digestKindNewFeedPost,
			authorUserID:  row.userID,
			authorDisplay: display,
			score:         score,
			occurredAt:    row.createdAt,
			lineHTML:      "<b>" + display + "</b> опубликовал(а) пост: «" + safeSnippet + "»",
			entityKey:     "post:" + strconv.Itoa(postID),
			feedPostID:    &postID,
			postSnippet:   &snipCopy,
		})
	}
}

func appendAuthorSummaryCandidates(
	ctx context.Context,
	pool *pgxpool.Pool,
	candidates *[]digestCandidate,
	authorCardCounts, authorPostCounts map[uuid.UUID]int,
	windowEnd time.Time,
) {
	seen := map[uuid.UUID]struct{}{}
	for id := range authorCardCounts {
		seen[id] = struct{}{}
	}
	for id := range authorPostCounts {
		seen[id] = struct{}{}
	}
	for authorID := range seen {
		cardCount := authorCardCounts[authorID]
		postCount := authorPostCounts[authorID]
		total := cardCount + postCount
		if total < 2 {
			continue
		}
		row, err := db.New(pool).GetUserDigestAuthorRowByID(ctx, pgconv.UUID(authorID))
		if err != nil {
			continue
		}
		username := pgconv.TextPtr(row.Username)
		displayName := pgconv.TextPtr(row.DisplayName)
		firstName := pgconv.TextPtr(row.FirstName)
		lastName := pgconv.TextPtr(row.LastName)
		profileSlug := row.ProfileSlug
		display := html.EscapeString(formatActorDisplay(username, displayName, firstName, lastName, &profileSlug))
		var cc, pc *int
		if cardCount > 0 {
			cc = &cardCount
		}
		if postCount > 0 {
			pc = &postCount
		}
		line := "<b>" + display + "</b> был(а) особенно активен(а): " + strconv.Itoa(total) +
			" новых событий за 48 часов"
		*candidates = append(*candidates, digestCandidate{
			kind:              digestKindAuthorActivitySummary,
			authorUserID:      authorID,
			authorDisplay:     display,
			score:             55.0 + float64(minInt(total, 10))*3.0,
			occurredAt:        windowEnd,
			lineHTML:          line,
			entityKey:         "summary:" + authorID.String(),
			activityCardCount: cc,
			activityPostCount: pc,
		})
	}
}

func sortCandidatesDesc(c []digestCandidate) {
	for i := 0; i < len(c); i++ {
		for j := i + 1; j < len(c); j++ {
			if c[j].score > c[i].score || (c[j].score == c[i].score && c[j].entityKey < c[i].entityKey) {
				c[i], c[j] = c[j], c[i]
			}
		}
	}
}

func formatRatingInt(r float64) string {
	return strconv.Itoa(int(math.Round(r)))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
