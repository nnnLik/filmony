package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const communityCursorPrefix = "fc1"

// CommunityAuthor matches catalog/film community author JSON.
type CommunityAuthor struct {
	ID           uuid.UUID `json:"id"`
	ProfileSlug  string    `json:"profile_slug"`
	Username     *string   `json:"username"`
	FirstName    *string   `json:"first_name"`
	LastName     *string   `json:"last_name"`
	PhotoURL     *string   `json:"photo_url"`
	DisplayName  *string   `json:"display_name"`
}

// CommunityCardItem matches community card list items.
type CommunityCardItem struct {
	ID          int             `json:"id"`
	Author      CommunityAuthor `json:"author"`
	Rating      float64         `json:"rating"`
	Company     string          `json:"company"`
	MoodBefore  string          `json:"mood_before"`
	MoodAfter   string          `json:"mood_after"`
	WatchNote   string          `json:"watch_note"`
	CustomTags  []string        `json:"custom_tags"`
	UpdatedAt   time.Time       `json:"updated_at"`
	IsFavorite  bool            `json:"is_favorite"`
}

// CommunityCardsPage paginates public rated cards.
type CommunityCardsPage struct {
	Items      []CommunityCardItem `json:"items"`
	NextCursor *string             `json:"next_cursor"`
}

// ListCommunityCards loads public rated cards for a catalog item and/or film.
func ListCommunityCards(
	ctx context.Context,
	pool *pgxpool.Pool,
	cursor string,
	limit int,
	catalogItemID *int,
	filmID *int,
) (CommunityCardsPage, error) {
	if catalogItemID == nil && filmID == nil {
		return CommunityCardsPage{}, errors.New("catalog_item_id or film_id is required")
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	var cursorTS *time.Time
	var cursorID *int
	if strings.TrimSpace(cursor) != "" {
		ts, cid, ok := DecodeCommunityCursor(strings.TrimSpace(cursor))
		if !ok {
			return CommunityCardsPage{}, ErrInvalidCursor
		}
		cursorTS = &ts
		cursorID = &cid
	}

	anchorSQL := ""
	args := []any{}
	argn := 1
	if catalogItemID != nil {
		if filmID != nil {
			anchorSQL = fmt.Sprintf(`(uc.catalog_item_id = $%d OR (uc.film_id = $%d AND uc.catalog_item_id IS NULL))`, argn, argn+1)
			args = append(args, *catalogItemID, *filmID)
			argn += 2
		} else {
			anchorSQL = fmt.Sprintf(`uc.catalog_item_id = $%d`, argn)
			args = append(args, *catalogItemID)
			argn++
		}
	} else {
		anchorSQL = fmt.Sprintf(`uc.film_id = $%d`, argn)
		args = append(args, *filmID)
		argn++
	}

	cursorSQL := ""
	if cursorTS != nil && cursorID != nil {
		cursorSQL = fmt.Sprintf(` AND (uc.updated_at < $%d OR (uc.updated_at = $%d AND uc.id < $%d))`, argn, argn, argn+1)
		args = append(args, *cursorTS, *cursorID)
		argn += 2
	}

	args = append(args, limit+1)
	limitArg := argn

	q := fmt.Sprintf(`
SELECT uc.id, uc.rating, uc.company, uc.mood_before, uc.mood_after, COALESCE(uc.watch_note, ''),
       uc.updated_at, uc.is_favorite,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
WHERE %s AND uc.is_planned IS FALSE%s
ORDER BY uc.updated_at DESC, uc.id DESC
LIMIT $%d`, anchorSQL, cursorSQL, limitArg)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return CommunityCardsPage{}, err
	}
	defer rows.Close()

	type row struct {
		cardID       int
		rating       float64
		company      string
		moodBefore   string
		moodAfter    string
		watchNote    string
		updatedAt    time.Time
		isFavorite   bool
		authorID     uuid.UUID
		profileSlug  string
		username     *string
		firstName    *string
		lastName     *string
		photoURL     *string
		displayName  *string
	}
	var pageRows []row
	for rows.Next() {
		var r row
		if err := rows.Scan(
			&r.cardID, &r.rating, &r.company, &r.moodBefore, &r.moodAfter, &r.watchNote,
			&r.updatedAt, &r.isFavorite,
			&r.authorID, &r.profileSlug, &r.username, &r.firstName, &r.lastName, &r.photoURL, &r.displayName,
		); err != nil {
			return CommunityCardsPage{}, err
		}
		pageRows = append(pageRows, r)
	}
	if err := rows.Err(); err != nil {
		return CommunityCardsPage{}, err
	}

	hasMore := len(pageRows) > limit
	if hasMore {
		pageRows = pageRows[:limit]
	}

	cardIDs := make([]int32, len(pageRows))
	for i, r := range pageRows {
		cardIDs[i] = int32(r.cardID)
	}
	tagsByCard := map[int][]string{}
	if len(cardIDs) > 0 {
		tagRows, err := pool.Query(ctx, `
SELECT card_id, tag FROM card_tag WHERE card_id = ANY($1::int[]) ORDER BY card_id, tag`, cardIDs)
		if err != nil {
			return CommunityCardsPage{}, err
		}
		defer tagRows.Close()
		for tagRows.Next() {
			var cid int
			var tag string
			if err := tagRows.Scan(&cid, &tag); err != nil {
				return CommunityCardsPage{}, err
			}
			tagsByCard[cid] = append(tagsByCard[cid], tag)
		}
	}

	items := make([]CommunityCardItem, 0, len(pageRows))
	for _, r := range pageRows {
		tags := tagsByCard[r.cardID]
		if tags == nil {
			tags = []string{}
		}
		items = append(items, CommunityCardItem{
			ID:         r.cardID,
			Rating:     r.rating,
			Company:    r.company,
			MoodBefore: r.moodBefore,
			MoodAfter:  r.moodAfter,
			WatchNote:  r.watchNote,
			CustomTags: tags,
			UpdatedAt:  r.updatedAt,
			IsFavorite: r.isFavorite,
			Author: CommunityAuthor{
				ID:          r.authorID,
				ProfileSlug: r.profileSlug,
				Username:    r.username,
				FirstName:   r.firstName,
				LastName:    r.lastName,
				PhotoURL:    r.photoURL,
				DisplayName: r.displayName,
			},
		})
	}

	var next *string
	if hasMore && len(pageRows) > 0 {
		last := pageRows[len(pageRows)-1]
		s := EncodeCommunityCursor(last.updatedAt, last.cardID)
		next = &s
	}
	if items == nil {
		items = []CommunityCardItem{}
	}
	return CommunityCardsPage{Items: items, NextCursor: next}, nil
}

// EncodeCommunityCursor matches Python encode_community_cursor.
func EncodeCommunityCursor(updatedAt time.Time, cardID int) string {
	us := updatedAt.UTC().UnixMicro()
	return fmt.Sprintf("%s.%d.%d", communityCursorPrefix, us, cardID)
}

// DecodeCommunityCursor matches Python decode_community_cursor.
func DecodeCommunityCursor(cursor string) (time.Time, int, bool) {
	parts := strings.Split(cursor, ".")
	if len(parts) != 3 || parts[0] != communityCursorPrefix {
		return time.Time{}, 0, false
	}
	var us int64
	var cid int
	if _, err := fmt.Sscanf(parts[1], "%d", &us); err != nil {
		return time.Time{}, 0, false
	}
	if _, err := fmt.Sscanf(parts[2], "%d", &cid); err != nil {
		return time.Time{}, 0, false
	}
	ts := time.UnixMicro(us).UTC()
	return ts, cid, true
}