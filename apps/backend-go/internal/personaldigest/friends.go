package personaldigest

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

type friendsDigestSection struct {
	TelegramLines []friendDigestLine `json:"telegram_lines"`
	InAppItems    []friendDigestLine `json:"in_app_items"`
}

type friendDigestLine struct {
	AuthorUserID  string  `json:"author_user_id"`
	AuthorDisplay string  `json:"author_display"`
	ProfileSlug   *string `json:"profile_slug"`
	LineText      string  `json:"line_text"`
}

type friendCandidate struct {
	authorUserID  uuid.UUID
	authorDisplay string
	profileSlug   string
	score         float64
	lineText      string
	entityKey     string
}

func buildFriendsSection(
	ctx context.Context,
	pool *pgxpool.Pool,
	recipientUserID uuid.UUID,
	windowStart, windowEnd time.Time,
) (*friendsDigestSection, error) {
	following, err := listFollowingUserIDs(ctx, pool, recipientUserID)
	if err != nil || len(following) == 0 {
		return nil, err
	}

	poolCandidates, err := collectSubscribedActivityDigestCandidates(ctx, pool, following, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	candidates, err := extendFriendsCandidates(ctx, pool, poolCandidates, following, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, nil
	}

	usersByID, err := loadFriendUsers(ctx, pool, candidates)
	if err != nil {
		return nil, err
	}

	var scored []friendCandidate
	for _, c := range candidates {
		line := lineTextForDigestCandidate(c)
		if line == "" {
			continue
		}
		u, ok := usersByID[c.authorUserID]
		if !ok {
			continue
		}
		scored = append(scored, friendCandidate{
			authorUserID:  c.authorUserID,
			authorDisplay: formatFriendDisplay(u),
			profileSlug:   u.profileSlug,
			score:         c.score,
			lineText:      line,
			entityKey:     c.entityKey,
		})
	}
	if len(scored) == 0 {
		return nil, nil
	}

	telegramKeys := selectDiverseFriendKeys(scored, 3)
	inAppKeys := selectDiverseFriendKeys(scored, 8)

	telegramLines := make([]friendDigestLine, 0, len(telegramKeys))
	inAppItems := make([]friendDigestLine, 0, len(inAppKeys))
	for _, item := range scored {
		slug := item.profileSlug
		if item.entityKey != "" {
			if _, ok := telegramKeys[item.entityKey]; ok {
				telegramLines = append(telegramLines, friendDigestLine{
					AuthorUserID:  item.authorUserID.String(),
					AuthorDisplay: item.authorDisplay,
					ProfileSlug:   nullableSlug(slug),
					LineText:      item.lineText,
				})
			}
			if _, ok := inAppKeys[item.entityKey]; ok {
				inAppItems = append(inAppItems, friendDigestLine{
					AuthorUserID:  item.authorUserID.String(),
					AuthorDisplay: item.authorDisplay,
					ProfileSlug:   nullableSlug(slug),
					LineText:      item.lineText,
				})
			}
		}
	}
	if len(telegramLines) == 0 && len(inAppItems) == 0 {
		return nil, nil
	}
	return &friendsDigestSection{TelegramLines: telegramLines, InAppItems: inAppItems}, nil
}

func nullableSlug(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	out := strings.TrimSpace(s)
	return &out
}

type friendUserRow struct {
	id          uuid.UUID
	username    *string
	displayName *string
	profileSlug string
}

func formatFriendDisplay(u friendUserRow) string {
	if u.displayName != nil && strings.TrimSpace(*u.displayName) != "" {
		return strings.TrimSpace(*u.displayName)
	}
	if u.username != nil && strings.TrimSpace(*u.username) != "" {
		return "@" + strings.TrimSpace(*u.username)
	}
	if u.profileSlug != "" {
		return u.profileSlug
	}
	return "Друг"
}

func listFollowingUserIDs(ctx context.Context, pool *pgxpool.Pool, followerID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := db.New(pool).ListFolloweeUserIDs(ctx, pgconv.UUID(followerID))
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(rows))
	for i, id := range rows {
		out[i] = pgconv.FromUUID(id)
	}
	return out, nil
}

func loadFriendUsers(ctx context.Context, pool *pgxpool.Pool, candidates []digestCandidate) (map[uuid.UUID]friendUserRow, error) {
	ids := map[uuid.UUID]struct{}{}
	for _, c := range candidates {
		ids[c.authorUserID] = struct{}{}
	}
	if len(ids) == 0 {
		return map[uuid.UUID]friendUserRow{}, nil
	}
	list := make([]uuid.UUID, 0, len(ids))
	for id := range ids {
		list = append(list, id)
	}
	rows, err := db.New(pool).ListSuggestedUsersByIDs(ctx, pgconv.UUIDs(list))
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]friendUserRow{}
	for _, row := range rows {
		u := friendUserRow{
			id: pgconv.FromUUID(row.ID), profileSlug: row.ProfileSlug,
			username: pgconv.TextPtr(row.Username), displayName: pgconv.TextPtr(row.DisplayName),
		}
		out[u.id] = u
	}
	return out, nil
}

func extendFriendsCandidates(
	ctx context.Context,
	pool *pgxpool.Pool,
	poolCandidates []digestCandidate,
	following []uuid.UUID,
	windowStart, windowEnd time.Time,
) ([]digestCandidate, error) {
	out := append([]digestCandidate(nil), poolCandidates...)
	ach, err := achievementFriendCandidates(ctx, pool, following, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	out = append(out, ach...)
	coll, err := collectionMilestoneCandidates(ctx, pool, following, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	out = append(out, coll...)
	return out, nil
}

func achievementFriendCandidates(
	ctx context.Context,
	pool *pgxpool.Pool,
	following []uuid.UUID,
	windowStart, windowEnd time.Time,
) ([]digestCandidate, error) {
	sqlRows, err := db.New(pool).ListPersonalDigestFriendAchievementRows(ctx, db.ListPersonalDigestFriendAchievementRowsParams{
		Column1:      pgconv.UUIDs(following),
		UnlockedAt:   pgtype.Timestamptz{Time: windowStart, Valid: true},
		UnlockedAt_2: pgtype.Timestamptz{Time: windowEnd, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	var out []digestCandidate
	for _, row := range sqlRows {
		uaID := int(row.ID)
		userID := pgconv.FromUUID(row.UserID)
		unlockedAt := row.UnlockedAt.Time
		if !row.UnlockedAt.Valid {
			unlockedAt = time.Time{}
		}
		title := row.Title
		username := pgconv.TextPtr(row.Username)
		displayName := pgconv.TextPtr(row.DisplayName)
		firstName := pgconv.TextPtr(row.FirstName)
		lastName := pgconv.TextPtr(row.LastName)
		profileSlug := row.ProfileSlug
		display := formatActorDisplay(username, displayName, firstName, lastName, &profileSlug)
		line := fmt.Sprintf("%s — ачивка «%s»", display, strings.TrimSpace(title))
		key := fmt.Sprintf("achievement:%d", uaID)
		out = append(out, digestCandidate{
			kind:          digestKindAuthorActivitySummary,
			authorUserID:  userID,
			authorDisplay: display,
			score:         72,
			occurredAt:    unlockedAt,
			lineHTML:      line,
			entityKey:     key,
		})
	}
	return out, nil
}

func collectionMilestoneCandidates(
	ctx context.Context,
	pool *pgxpool.Pool,
	following []uuid.UUID,
	windowStart, windowEnd time.Time,
) ([]digestCandidate, error) {
	sqlRows, err := db.New(pool).ListPersonalDigestCollectionMilestoneRows(ctx, db.ListPersonalDigestCollectionMilestoneRowsParams{
		Column1:       pgconv.UUIDs(following),
		CompletedAt:   pgtype.Timestamptz{Time: windowStart, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: windowEnd, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	var out []digestCandidate
	for _, row := range sqlRows {
		userID := pgconv.FromUUID(row.UserID)
		slug, collTitle := row.Slug, row.Title
		count := int(row.Column4)
		username := pgconv.TextPtr(row.Username)
		displayName := pgconv.TextPtr(row.DisplayName)
		firstName := pgconv.TextPtr(row.FirstName)
		lastName := pgconv.TextPtr(row.LastName)
		profileSlug := row.ProfileSlug
		display := formatActorDisplay(username, displayName, firstName, lastName, &profileSlug)
		title := collTitle
		if strings.TrimSpace(title) == "" {
			title = slug
		}
		line := fmt.Sprintf("%s — +%d в «%s»", display, count, title)
		key := fmt.Sprintf("collection:%s:%s", userID.String(), slug)
		score := 68.0 + math.Min(float64(count), 10)
		out = append(out, digestCandidate{
			kind:          digestKindAuthorActivitySummary,
			authorUserID:  userID,
			authorDisplay: display,
			score:         score,
			occurredAt:    windowEnd,
			lineHTML:      line,
			entityKey:     key,
		})
	}
	return out, nil
}

func lineTextForDigestCandidate(c digestCandidate) string {
	switch c.kind {
	case digestKindNewUserCard, digestKindHighRatingCard:
		title := "фильм"
		if c.filmTitle != nil && *c.filmTitle != "" {
			title = *c.filmTitle
		}
		if c.rating != nil {
			return fmt.Sprintf("«%s» (%.0f)", title, *c.rating)
		}
		return fmt.Sprintf("«%s»", title)
	case digestKindNewFeedPost:
		if c.postSnippet != nil && *c.postSnippet != "" {
			return *c.postSnippet
		}
		return "новый пост"
	case digestKindAuthorActivitySummary:
		if strings.HasPrefix(c.entityKey, "achievement:") || strings.HasPrefix(c.entityKey, "collection:") {
			parts := strings.SplitN(c.lineHTML, " — ", 2)
			if len(parts) == 2 {
				return parts[1]
			}
			return c.lineHTML
		}
		cardCount := 0
		postCount := 0
		if c.activityCardCount != nil {
			cardCount = *c.activityCardCount
		}
		if c.activityPostCount != nil {
			postCount = *c.activityPostCount
		}
		total := cardCount + postCount
		if total >= 2 {
			genreHint := ""
			if len(c.filmGenres) > 0 {
				genreHint = fmt.Sprintf(" · топ жанр: %s", c.filmGenres[0])
			}
			return fmt.Sprintf("%d оценки%s", total, genreHint)
		}
	}
	return ""
}

func selectDiverseFriendKeys(candidates []friendCandidate, limit int) map[string]struct{} {
	byAuthor := map[uuid.UUID]friendCandidate{}
	for _, c := range candidates {
		prev, ok := byAuthor[c.authorUserID]
		if !ok || c.score > prev.score || (c.score == prev.score && c.entityKey < prev.entityKey) {
			byAuthor[c.authorUserID] = c
		}
	}
	deduped := make([]friendCandidate, 0, len(byAuthor))
	for _, c := range byAuthor {
		deduped = append(deduped, c)
	}
	sortFriendCandidates(deduped)

	selected := make(map[string]struct{})
	var picked []friendCandidate
	for _, c := range deduped {
		if len(picked) >= limit {
			break
		}
		dup := false
		for _, p := range picked {
			if p.authorUserID == c.authorUserID {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		picked = append(picked, c)
		selected[c.entityKey] = struct{}{}
	}
	return selected
}

func sortFriendCandidates(c []friendCandidate) {
	for i := 0; i < len(c); i++ {
		for j := i + 1; j < len(c); j++ {
			if c[j].score > c[i].score || (c[j].score == c[i].score && c[j].entityKey < c[i].entityKey) {
				c[i], c[j] = c[j], c[i]
			}
		}
	}
}
