package profile

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/watchlist"
)

type rawEntry struct {
	id        int
	cardID    string
	watchTag  string
	watchWith *uuid.UUID
	watchList []uuid.UUID
	created   time.Time
}

// ListUserWatchlist returns paginated watchlist entries for a profile.
func ListUserWatchlist(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, cursor string, limit int) (WatchlistEntryPage, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	var cursorTS *time.Time
	var cursorID *int
	if strings.TrimSpace(cursor) != "" {
		ts, id, ok := decodeWatchlistCursor(cursor)
		if !ok {
			return WatchlistEntryPage{}, ErrInvalidCursor
		}
		cursorTS = &ts
		cursorID = &id
	}
	args := []any{userID}
	where := `WHERE we.user_id = $1`
	argn := 2
	if cursorTS != nil && cursorID != nil {
		where += fmt.Sprintf(` AND (we.created_at < $%d OR (we.created_at = $%d AND we.id < $%d))`, argn, argn, argn+1)
		args = append(args, *cursorTS, *cursorID)
		argn += 2
	}
	args = append(args, limit+1)
	q := `
SELECT we.id, we.card_id, we.provider_meta, we.watch_tag, we.watch_with_user_id, we.watch_with_user_ids, we.created_at
FROM watchlist_entry we
` + where + `
ORDER BY we.created_at DESC, we.id DESC
LIMIT $` + strconv.Itoa(argn)
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return WatchlistEntryPage{}, err
	}
	defer rows.Close()

	var entries []rawEntry
	for rows.Next() {
		var e rawEntry
		var metaJSON []byte
		var watchIDs []uuid.UUID
		if err := rows.Scan(&e.id, &e.cardID, &metaJSON, &e.watchTag, &e.watchWith, &watchIDs, &e.created); err != nil {
			return WatchlistEntryPage{}, err
		}
		_ = metaJSON
		e.watchList = watchIDs
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return WatchlistEntryPage{}, err
	}
	hasMore := len(entries) > limit
	if hasMore {
		entries = entries[:limit]
	}
	plannedByKey, err := watchlist.LoadPlannedUserCardIDsByKey(ctx, pool, userID)
	if err != nil {
		return WatchlistEntryPage{}, err
	}
	items := make([]WatchlistEntryItem, 0, len(entries))
	for _, e := range entries {
		items = append(items, hydrateWatchlistEntry(ctx, pool, e, plannedByKey))
	}
	var next *string
	if hasMore && len(entries) > 0 {
		last := entries[len(entries)-1]
		cur := encodeWatchlistCursor(last.created, last.id)
		next = &cur
	}
	return WatchlistEntryPage{Items: items, NextCursor: next}, nil
}

func encodeWatchlistCursor(t time.Time, id int) string {
	return fmt.Sprintf("wle1.%d.%d", t.UTC().UnixMicro(), id)
}

func decodeWatchlistCursor(cur string) (time.Time, int, bool) {
	parts := strings.Split(cur, ".")
	if len(parts) != 3 || parts[0] != "wle1" {
		return time.Time{}, 0, false
	}
	var us int64
	var id int
	if _, err := fmt.Sscanf(parts[1]+" "+parts[2], "%d %d", &us, &id); err != nil {
		return time.Time{}, 0, false
	}
	return time.UnixMicro(us).UTC(), id, true
}

// HydrateWatchlistEntryForUser returns one watchlist row in API shape.
func HydrateWatchlistEntryForUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, entryID int) (WatchlistEntryItem, error) {
	var e rawEntry
	var metaJSON []byte
	var watchIDs []uuid.UUID
	err := pool.QueryRow(ctx, `
SELECT we.id, we.card_id, we.provider_meta, we.watch_tag, we.watch_with_user_id, we.watch_with_user_ids, we.created_at
FROM watchlist_entry we
WHERE we.user_id = $1 AND we.id = $2`, userID, entryID).Scan(
		&e.id, &e.cardID, &metaJSON, &e.watchTag, &e.watchWith, &watchIDs, &e.created,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return WatchlistEntryItem{}, err
		}
		return WatchlistEntryItem{}, err
	}
	_ = metaJSON
	e.watchList = watchIDs
	plannedByKey, err := watchlist.LoadPlannedUserCardIDsByKey(ctx, pool, userID)
	if err != nil {
		return WatchlistEntryItem{}, err
	}
	return hydrateWatchlistEntry(ctx, pool, e, plannedByKey), nil
}

func hydrateWatchlistEntry(ctx context.Context, pool *pgxpool.Pool, e rawEntry, plannedByKey map[string]int) WatchlistEntryItem {
	lookupKey := e.cardID
	var legacyMeta *watchlist.LegacyCatalogItemResolution
	if _, legacy := watchlist.ParseLegacyCatalogItemCardID(e.cardID); legacy {
		if res, err := watchlist.ResolveLegacyCatalogItemCardID(ctx, pool, e.cardID); err == nil && res.CanonicalCardID != "" {
			legacyMeta = &res
			lookupKey = res.CanonicalCardID
		}
	}
	provider := "unknown"
	if strings.HasPrefix(lookupKey, "kp:") {
		provider = "kinopoisk"
	}
	title := e.cardID
	var poster *string
	var year *int
	var filmID, kpID *int
	var genres []string
	if legacyMeta != nil {
		title = legacyMeta.Title
		poster = legacyMeta.PosterURL
		filmID = legacyMeta.FilmID
		kpID = legacyMeta.KinopoiskID
		if filmID != nil {
			var fy *int
			var g []string
			if err := pool.QueryRow(ctx, `
SELECT year, genres FROM film WHERE id = $1`, *filmID).Scan(&fy, &g); err == nil {
				year = fy
				genres = g
			}
		}
	} else if provider == "kinopoisk" {
		kpStr := strings.TrimPrefix(lookupKey, "kp:")
		if kp, err := strconv.Atoi(kpStr); err == nil {
			kpID = &kp
			var fid int
			var ft string
			var fy *int
			var fp *string
			var g []string
			err := pool.QueryRow(ctx, `
SELECT id, title, year, poster_url, genres FROM film WHERE kinopoisk_id = $1`, kp).Scan(&fid, &ft, &fy, &fp, &g)
			if err == nil {
				filmID = &fid
				title = ft
				year = fy
				poster = fp
				genres = g
			} else {
				title = fmt.Sprintf("Kinopoisk #%d", kp)
			}
		}
	}
	if genres == nil {
		genres = []string{}
	}
	if e.watchList == nil {
		e.watchList = []uuid.UUID{}
	}
	var plannedUserCardID *int
	if plannedByKey != nil {
		if pid, ok := plannedByKey[lookupKey]; ok {
			plannedUserCardID = &pid
		}
	}
	ext := strings.TrimPrefix(lookupKey, "kp:")
	var filmTitle, filmPoster *string
	var filmYear *int
	if provider == "kinopoisk" {
		filmTitle = &title
		filmYear = year
		filmPoster = poster
	}
	return WatchlistEntryItem{
		EntryID: e.id, CardID: e.cardID, Provider: provider, Title: title, PosterURL: poster, Year: year,
		WatchTag: e.watchTag, WatchWithUserID: e.watchWith, WatchWithUserIDs: e.watchList, CreatedAt: e.created,
		FilmID: filmID, FilmKinopoiskID: kpID, FilmGenres: genres, ExternalID: &ext,
		PlannedUserCardID: plannedUserCardID,
		FilmTitle:         filmTitle, FilmYear: filmYear, FilmPosterURL: filmPoster,
	}
}
