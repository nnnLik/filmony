package controversy

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// DigestPrimary is the subset of WeeklyControversyResult used in personal digest.
type DigestPrimary struct {
	Title            string
	Spread           float64
	AnchorFilmID     *int
	PolarLowDisplay  string
	PolarHighDisplay string
}

type anchorKey struct {
	kind string // "film" or "catalog"
	id   int
}

type ratedCardRow struct {
	cardID        int
	userID        uuid.UUID
	filmID        *int
	catalogItemID *int
	displayTitle  *string
	rating        float64
	completedAt   *time.Time
}

type spreadStats struct {
	spread     float64
	raterCount int
	minRating  float64
	maxRating  float64
}

type anchorCandidate struct {
	anchor anchorKey
	stats  spreadStats
}

// ComputeWeeklyBundle finds the most controversial title in the viewer's following circle.
func ComputeWeeklyBundle(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, now time.Time) (*DigestPrimary, error) {
	now = now.UTC()
	following, err := listFollowing(ctx, pool, viewerID)
	if err != nil || len(following) == 0 {
		return nil, err
	}
	cards, err := loadCircleRatedCards(ctx, pool, following)
	if err != nil || len(cards) == 0 {
		return nil, err
	}
	windowStart := ratingWindowStart(now)
	recentAnchors := anchorsWithRecentActivity(cards, windowStart)
	if len(recentAnchors) == 0 {
		return nil, nil
	}

	var candidates []anchorCandidate
	for anchor := range recentAnchors {
		stats := controversyForAnchor(cards, anchor, windowStart)
		if stats != nil {
			candidates = append(candidates, anchorCandidate{anchor: anchor, stats: *stats})
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	sortCandidates(candidates)

	userIDs := map[uuid.UUID]struct{}{viewerID: {}}
	for _, c := range cards {
		userIDs[c.userID] = struct{}{}
	}
	displays, err := loadUserDisplays(ctx, pool, userIDs)
	if err != nil {
		return nil, err
	}

	best := candidates[0]
	title := resolveAnchorTitle(ctx, pool, best.anchor, cards)
	anchorCards := filterAnchorCards(cards, best.anchor)
	low, high := pickPolarDisplays(anchorCards, best.stats.minRating, best.stats.maxRating, displays)

	var filmID *int
	if best.anchor.kind == "film" {
		id := best.anchor.id
		filmID = &id
	}
	return &DigestPrimary{
		Title:            title,
		Spread:           best.stats.spread,
		AnchorFilmID:     filmID,
		PolarLowDisplay:  low,
		PolarHighDisplay: high,
	}, nil
}

func listFollowing(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := db.New(pool).ListFolloweeUserIDs(ctx, pgconv.UUID(viewerID))
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(rows))
	for i, id := range rows {
		out[i] = pgconv.FromUUID(id)
	}
	return out, nil
}

func loadCircleRatedCards(ctx context.Context, pool *pgxpool.Pool, following []uuid.UUID) ([]ratedCardRow, error) {
	rows, err := db.New(pool).ListCircleRatedUserCardsByUserIDs(ctx, pgconv.UUIDs(following))
	if err != nil {
		return nil, err
	}
	out := make([]ratedCardRow, 0, len(rows))
	for _, row := range rows {
		var r ratedCardRow
		r.cardID = int(row.ID)
		r.userID = pgconv.FromUUID(row.UserID)
		r.filmID = pgconv.Int4Ptr(row.FilmID)
		r.catalogItemID = pgconv.Int4Ptr(row.CatalogItemID)
		if row.DisplayTitle.Valid {
			s := row.DisplayTitle.String
			r.displayTitle = &s
		}
		r.rating = row.Rating
		if row.CompletedAt.Valid {
			t := row.CompletedAt.Time
			r.completedAt = &t
		}
		out = append(out, r)
	}
	return out, nil
}

func anchorFromParts(filmID, catalogID *int) *anchorKey {
	if filmID != nil {
		return &anchorKey{kind: "film", id: *filmID}
	}
	if catalogID != nil {
		return &anchorKey{kind: "catalog", id: *catalogID}
	}
	return nil
}

func cardMatchesAnchor(card ratedCardRow, anchor anchorKey) bool {
	key := anchorFromParts(card.filmID, card.catalogItemID)
	return key != nil && *key == anchor
}

func anchorsWithRecentActivity(cards []ratedCardRow, windowStart time.Time) map[anchorKey]struct{} {
	out := map[anchorKey]struct{}{}
	for _, card := range cards {
		if !isRecentCard(card, windowStart) {
			continue
		}
		if key := anchorFromParts(card.filmID, card.catalogItemID); key != nil {
			out[*key] = struct{}{}
		}
	}
	return out
}

func isRecentCard(card ratedCardRow, windowStart time.Time) bool {
	if card.completedAt == nil {
		return false
	}
	return card.completedAt.UTC().After(windowStart) || card.completedAt.UTC().Equal(windowStart)
}

func controversyForAnchor(cards []ratedCardRow, anchor anchorKey, windowStart time.Time) *spreadStats {
	anchorCards := filterAnchorCards(cards, anchor)
	var recent []ratedCardRow
	for _, c := range anchorCards {
		if isRecentCard(c, windowStart) {
			recent = append(recent, c)
		}
	}
	if stats := spreadFromRatings(latestRatingsByUser(recent)); stats != nil {
		return stats
	}
	return spreadFromRatings(latestRatingsByUser(anchorCards))
}

func filterAnchorCards(cards []ratedCardRow, anchor anchorKey) []ratedCardRow {
	var out []ratedCardRow
	for _, c := range cards {
		if cardMatchesAnchor(c, anchor) {
			out = append(out, c)
		}
	}
	return out
}

func latestRatingsByUser(cards []ratedCardRow) map[uuid.UUID]float64 {
	latest := latestCardByUser(cards)
	out := make(map[uuid.UUID]float64, len(latest))
	for uid, card := range latest {
		out[uid] = card.rating
	}
	return out
}

func latestCardByUser(cards []ratedCardRow) map[uuid.UUID]ratedCardRow {
	picked := map[uuid.UUID]ratedCardRow{}
	for _, card := range cards {
		prev, ok := picked[card.userID]
		if !ok {
			picked[card.userID] = card
			continue
		}
		if cardCompletedAt(card).After(cardCompletedAt(prev)) ||
			(cardCompletedAt(card).Equal(cardCompletedAt(prev)) && card.cardID > prev.cardID) {
			picked[card.userID] = card
		}
	}
	return picked
}

func cardCompletedAt(card ratedCardRow) time.Time {
	if card.completedAt == nil {
		return time.Time{}
	}
	return card.completedAt.UTC()
}

func spreadFromRatings(ratings map[uuid.UUID]float64) *spreadStats {
	if len(ratings) < minRaterCount {
		return nil
	}
	var minR, maxR float64
	first := true
	for _, v := range ratings {
		if first {
			minR, maxR = v, v
			first = false
			continue
		}
		if v < minR {
			minR = v
		}
		if v > maxR {
			maxR = v
		}
	}
	return &spreadStats{
		spread:     maxR - minR,
		raterCount: len(ratings),
		minRating:  minR,
		maxRating:  maxR,
	}
}

func sortCandidates(c []anchorCandidate) {
	for i := 0; i < len(c); i++ {
		for j := i + 1; j < len(c); j++ {
			a, b := c[i], c[j]
			swap := b.stats.spread > a.stats.spread ||
				(b.stats.spread == a.stats.spread && b.stats.raterCount > a.stats.raterCount) ||
				(b.stats.spread == a.stats.spread && b.stats.raterCount == a.stats.raterCount &&
					(b.anchor.kind > a.anchor.kind || (b.anchor.kind == a.anchor.kind && b.anchor.id < a.anchor.id)))
			if swap {
				c[i], c[j] = c[j], c[i]
			}
		}
	}
}

func loadUserDisplays(ctx context.Context, pool *pgxpool.Pool, ids map[uuid.UUID]struct{}) (map[uuid.UUID]string, error) {
	list := make([]uuid.UUID, 0, len(ids))
	for id := range ids {
		list = append(list, id)
	}
	rows, err := db.New(pool).ListControversyUserDisplayFieldsByIDs(ctx, pgconv.UUIDs(list))
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]string{}
	for _, row := range rows {
		id := pgconv.FromUUID(row.ID)
		var displayName, firstName, lastName *string
		if row.DisplayName.Valid {
			displayName = &row.DisplayName.String
		}
		if row.FirstName.Valid {
			firstName = &row.FirstName.String
		}
		if row.LastName.Valid {
			lastName = &row.LastName.String
		}
		out[id] = formatUserDisplay(displayName, firstName, lastName, row.ProfileSlug)
	}
	return out, nil
}

func formatUserDisplay(displayName, firstName, lastName *string, slug string) string {
	if displayName != nil && *displayName != "" {
		return *displayName
	}
	var parts []string
	if firstName != nil && *firstName != "" {
		parts = append(parts, *firstName)
	}
	if lastName != nil && *lastName != "" {
		parts = append(parts, *lastName)
	}
	if joined := joinTrim(parts); joined != "" {
		return joined
	}
	if slug != "" {
		return slug
	}
	return "Пользователь"
}

func joinTrim(parts []string) string {
	s := ""
	for i, p := range parts {
		if i > 0 {
			s += " "
		}
		s += p
	}
	return s
}

func resolveAnchorTitle(ctx context.Context, pool *pgxpool.Pool, anchor anchorKey, cards []ratedCardRow) string {
	if anchor.kind == "film" {
		var title *string
		t, err := db.New(pool).GetFilmTitleByID(ctx, int32(anchor.id))
		if err == nil && t != "" {
			title = &t
		}
		if err == nil && title != nil && *title != "" {
			return *title
		}
	}
	for _, card := range cards {
		if cardMatchesAnchor(card, anchor) && card.displayTitle != nil && *card.displayTitle != "" {
			return *card.displayTitle
		}
	}
	return "Без названия"
}

func pickPolarDisplays(cards []ratedCardRow, minRating, maxRating float64, displays map[uuid.UUID]string) (low, high string) {
	latest := latestCardByUser(cards)
	low = pickPolarDisplay(latest, minRating, displays)
	high = pickPolarDisplay(latest, maxRating, displays)
	return low, high
}

func pickPolarDisplay(latest map[uuid.UUID]ratedCardRow, target float64, displays map[uuid.UUID]string) string {
	var best *ratedCardRow
	for uid, card := range latest {
		if card.rating != target {
			continue
		}
		if best == nil || cardCompletedAt(card).After(cardCompletedAt(*best)) ||
			(cardCompletedAt(card).Equal(cardCompletedAt(*best)) && card.cardID > best.cardID) {
			c := card
			best = &c
			_ = uid
		}
	}
	if best == nil {
		return ""
	}
	if d, ok := displays[best.userID]; ok {
		return d
	}
	return "Пользователь"
}
