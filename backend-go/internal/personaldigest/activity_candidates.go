package personaldigest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"html"
	"math"
	"math/rand"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	digestIntervalHours   = 48
	minCandidateScore     = 40.0
	maxCandidatePoolSize  = 30
	digestItemCount       = 3
	snippetMaxLen         = 120
)

var inlineTokenRE = regexp.MustCompile(`⟦[^⟧]+⟧`)

type digestCandidateKind string

const (
	digestKindNewUserCard          digestCandidateKind = "new_user_card"
	digestKindNewFeedPost          digestCandidateKind = "new_feed_post"
	digestKindHighRatingCard       digestCandidateKind = "high_rating_card"
	digestKindAuthorActivitySummary digestCandidateKind = "author_activity_summary"
)

type digestCandidate struct {
	kind               digestCandidateKind
	authorUserID       uuid.UUID
	authorDisplay      string
	score              float64
	occurredAt         time.Time
	lineHTML           string
	entityKey          string
	cardID             *int
	feedPostID         *int
	filmTitle          *string
	filmYear           *int
	filmGenres         []string
	filmCountries      []string
	primaryDirector    *string
	tags               []string
	rating             *float64
	isFavorite         bool
	moodAfter          *string
	postSnippet        *string
	activityCardCount  *int
	activityPostCount  *int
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

func deterministicRNG(recipientUserID uuid.UUID, windowStart time.Time) *rand.Rand {
	seedMaterial := recipientUserID.String() + ":" + windowStart.UTC().Format(time.RFC3339Nano)
	h := sha256.Sum256([]byte(seedMaterial))
	seed := int64(h[0])<<56 | int64(h[1])<<48 | int64(h[2])<<40 | int64(h[3])<<32 |
		int64(h[4])<<24 | int64(h[5])<<16 | int64(h[6])<<8 | int64(h[7])
	return rand.New(rand.NewSource(seed))
}

func digestPayloadHash(candidates []digestCandidate) string {
	if len(candidates) == 0 {
		sum := sha256.Sum256([]byte("empty"))
		return hex.EncodeToString(sum[:])
	}
	keys := make([]string, len(candidates))
	for i, c := range candidates {
		keys[i] = c.entityKey
	}
	sortStrings(keys)
	joined := strings.Join(keys, "|")
	sum := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(sum[:])
}

func sortStrings(s []string) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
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
	if err := appendAuthorSummaryCandidates(ctx, pool, &candidates, authorCardCounts, authorPostCounts, windowEnd); err != nil {
		return nil, err
	}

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
	rows, err := pool.Query(ctx, `
SELECT uc.id, uc.user_id, u.username, u.display_name, u.first_name, u.last_name, u.profile_slug,
       uc.rating, uc.is_favorite, uc.mood_after, uc.created_at, uc.display_title,
       f.title, f.year, f.genres, f.countries, f.primary_director_name
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = ANY($1)
  AND uc.created_at >= $2
  AND uc.created_at < $3
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
ORDER BY uc.created_at DESC, uc.id DESC`, following, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []cardDigestRow
	for rows.Next() {
		var r cardDigestRow
		if err := rows.Scan(
			&r.cardID, &r.userID, &r.username, &r.displayName, &r.firstName, &r.lastName, &r.profileSlug,
			&r.rating, &r.isFavorite, &r.moodAfter, &r.createdAt, &r.displayTitle,
			&r.filmTitle, &r.filmYear, &r.genres, &r.countries, &r.primaryDirectorName,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func loadPostRows(ctx context.Context, pool *pgxpool.Pool, following []uuid.UUID, windowStart, windowEnd time.Time) ([]postDigestRow, error) {
	rows, err := pool.Query(ctx, `
SELECT fp.id, fp.user_id, fp.body, fp.created_at,
       u.username, u.display_name, u.first_name, u.last_name, u.profile_slug
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
WHERE fp.user_id = ANY($1)
  AND fp.created_at >= $2
  AND fp.created_at < $3
ORDER BY fp.created_at DESC, fp.id DESC`, following, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []postDigestRow
	for rows.Next() {
		var r postDigestRow
		if err := rows.Scan(
			&r.postID, &r.userID, &r.body, &r.createdAt,
			&r.username, &r.displayName, &r.firstName, &r.lastName, &r.profileSlug,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func loadTagsByCardID(ctx context.Context, pool *pgxpool.Pool, cardIDs []int) (map[int][]string, error) {
	if len(cardIDs) == 0 {
		return map[int][]string{}, nil
	}
	rows, err := pool.Query(ctx, `
SELECT card_id, tag FROM card_tag WHERE card_id = ANY($1) ORDER BY card_id, tag`, cardIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]string{}
	for rows.Next() {
		var cardID int
		var tag string
		if err := rows.Scan(&cardID, &tag); err != nil {
			return nil, err
		}
		out[cardID] = append(out[cardID], strings.TrimSpace(tag))
	}
	return out, rows.Err()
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
			kind:           digestKindNewUserCard,
			authorUserID:   row.userID,
			authorDisplay:  display,
			score:          baseScore,
			occurredAt:     row.createdAt,
			lineHTML:       line,
			entityKey:      "card:" + itoa(cardID),
			cardID:         &cardID,
			filmTitle:      &titleRaw,
			filmYear:       row.filmYear,
			filmGenres:     genres,
			filmCountries:  countries,
			primaryDirector: directorName,
			tags:           tags,
			rating:         &ratingCopy,
			isFavorite:     row.isFavorite,
			moodAfter:      &mood,
		})
		if rating >= 9.0 {
			highLine := "<b>" + display + "</b> поставил(а) «" + title + "» очень высокую оценку — " +
				formatRatingInt(rating) + "/10"
			*candidates = append(*candidates, digestCandidate{
				kind:          digestKindHighRatingCard,
				authorUserID:  row.userID,
				authorDisplay: display,
				score:         95.0 + freshness + (rating-9.0)*5.0,
				occurredAt:    row.createdAt,
				lineHTML:      highLine,
				entityKey:     "high:" + itoa(cardID),
				cardID:        &cardID,
				filmTitle:     &titleRaw,
				filmYear:      row.filmYear,
				filmGenres:    genres,
				filmCountries: countries,
				primaryDirector: directorName,
				tags:          tags,
				rating:        &ratingCopy,
				isFavorite:    row.isFavorite,
				moodAfter:     &mood,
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
			entityKey:     "post:" + itoa(postID),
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
) error {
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
		var username, displayName, firstName, lastName *string
		var profileSlug string
		err := pool.QueryRow(ctx, `
SELECT username, display_name, first_name, last_name, profile_slug
FROM "user" WHERE id = $1`, authorID).Scan(&username, &displayName, &firstName, &lastName, &profileSlug)
		if err != nil {
			continue
		}
		display := html.EscapeString(formatActorDisplay(username, displayName, firstName, lastName, &profileSlug))
		var cc, pc *int
		if cardCount > 0 {
			cc = &cardCount
		}
		if postCount > 0 {
			pc = &postCount
		}
		line := "<b>" + display + "</b> был(а) особенно активен(а): " + itoa(total) +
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
	return nil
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

// selectSubscribedActivityDigestItems picks up to limit items with diversity constraints.
func selectSubscribedActivityDigestItems(
	pool []digestCandidate,
	recipientUserID uuid.UUID,
	windowStart time.Time,
	limit int,
) []digestCandidate {
	if len(pool) == 0 {
		return nil
	}
	if limit <= 0 {
		limit = digestItemCount
	}
	rng := deterministicRNG(recipientUserID, windowStart)

	byAuthorKind := map[string]digestCandidate{}
	for _, candidate := range pool {
		key := candidate.authorUserID.String() + ":" + string(candidate.kind)
		prev, ok := byAuthorKind[key]
		if !ok || candidate.score > prev.score {
			byAuthorKind[key] = candidate
		}
	}
	deduped := make([]digestCandidate, 0, len(byAuthorKind))
	for _, c := range byAuthorKind {
		deduped = append(deduped, c)
	}
	sortCandidatesDesc(deduped)

	var selected []digestCandidate
	authorCounts := map[uuid.UUID]int{}
	kindCounts := map[digestCandidateKind]int{}

	canAdd := func(c digestCandidate) bool {
		if authorCounts[c.authorUserID] >= 1 {
			return false
		}
		return kindCounts[c.kind] < 2
	}

	remaining := append([]digestCandidate(nil), deduped...)
	for len(remaining) > 0 && len(selected) < limit {
		var eligible []digestCandidate
		for _, c := range remaining {
			if canAdd(c) {
				eligible = append(eligible, c)
			}
		}
		if len(eligible) == 0 {
			break
		}
		weights := make([]float64, len(eligible))
		for i, c := range eligible {
			w := c.score
			if w < 1 {
				w = 1
			}
			weights[i] = w
		}
		pick := weightedChoice(rng, eligible, weights)
		selected = append(selected, pick)
		authorCounts[pick.authorUserID]++
		kindCounts[pick.kind]++
		next := remaining[:0]
		for _, c := range remaining {
			if c.entityKey != pick.entityKey {
				next = append(next, c)
			}
		}
		remaining = next
	}

	selectedSet := map[string]struct{}{}
	authorSelected := map[uuid.UUID]struct{}{}
	for _, s := range selected {
		selectedSet[s.entityKey] = struct{}{}
		authorSelected[s.authorUserID] = struct{}{}
	}
	if len(selected) < limit {
		for _, candidate := range deduped {
			if _, ok := selectedSet[candidate.entityKey]; ok {
				continue
			}
			if _, ok := authorSelected[candidate.authorUserID]; ok {
				continue
			}
			selected = append(selected, candidate)
			selectedSet[candidate.entityKey] = struct{}{}
			authorSelected[candidate.authorUserID] = struct{}{}
			if len(selected) >= limit {
				break
			}
		}
	}
	if len(selected) < limit {
		for _, candidate := range deduped {
			if _, ok := selectedSet[candidate.entityKey]; ok {
				continue
			}
			selected = append(selected, candidate)
			selectedSet[candidate.entityKey] = struct{}{}
			if len(selected) >= limit {
				break
			}
		}
	}
	if len(selected) > limit {
		selected = selected[:limit]
	}
	return selected
}

func weightedChoice(rng *rand.Rand, eligible []digestCandidate, weights []float64) digestCandidate {
	var total float64
	for _, w := range weights {
		total += w
	}
	x := rng.Float64() * total
	for i, w := range weights {
		x -= w
		if x <= 0 {
			return eligible[i]
		}
	}
	return eligible[len(eligible)-1]
}

func formatRatingInt(r float64) string {
	return itoa(int(math.Round(r)))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// digestInterval is exported for tests/documentation parity with Python DIGEST_INTERVAL.
func digestInterval() time.Duration {
	return time.Duration(digestIntervalHours) * time.Hour
}