package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	q := db.New(pool)
	uid := pgconv.UUID(userID)
	fetchLimit := int32(limit + 1)
	var sqlRows []db.ListWatchlistEntriesByUserRow
	var err error
	if cursorTS != nil && cursorID != nil {
		before, qerr := q.ListWatchlistEntriesByUserBeforeCursor(ctx, db.ListWatchlistEntriesByUserBeforeCursorParams{
			UserID:    uid,
			CreatedAt: pgtype.Timestamp{Time: *cursorTS, Valid: true},
			ID:        int32(*cursorID),
			Limit:     fetchLimit,
		})
		err = qerr
		sqlRows = mapWatchlistBeforeCursor(before)
	} else {
		sqlRows, err = q.ListWatchlistEntriesByUser(ctx, db.ListWatchlistEntriesByUserParams{
			UserID: uid,
			Limit:  fetchLimit,
		})
	}
	if err != nil {
		return WatchlistEntryPage{}, err
	}

	var entries []rawEntry
	for _, row := range sqlRows {
		e := rawEntry{id: int(row.ID), cardID: row.CardID, watchTag: row.WatchTag, created: row.CreatedAt.Time}
		if row.WatchWithUserID.Valid {
			id := pgconv.FromUUID(row.WatchWithUserID)
			e.watchWith = &id
		}
		_ = json.Unmarshal(row.WatchWithUserIds, &e.watchList)
		if !row.CreatedAt.Valid {
			e.created = time.Time{}
		}
		_ = row.ProviderMeta
		entries = append(entries, e)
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
func mapWatchlistBeforeCursor(rows []db.ListWatchlistEntriesByUserBeforeCursorRow) []db.ListWatchlistEntriesByUserRow {
	out := make([]db.ListWatchlistEntriesByUserRow, len(rows))
	for i, r := range rows {
		out[i] = db.ListWatchlistEntriesByUserRow(r)
	}
	return out
}

func HydrateWatchlistEntryForUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, entryID int) (WatchlistEntryItem, error) {
	row, err := db.New(pool).GetWatchlistEntryByUserAndID(ctx, db.GetWatchlistEntryByUserAndIDParams{
		UserID: pgconv.UUID(userID),
		ID:     int32(entryID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return WatchlistEntryItem{}, err
		}
		return WatchlistEntryItem{}, err
	}
	e := rawEntry{id: int(row.ID), cardID: row.CardID, watchTag: row.WatchTag, created: row.CreatedAt.Time}
	if row.WatchWithUserID.Valid {
		id := pgconv.FromUUID(row.WatchWithUserID)
		e.watchWith = &id
	}
	_ = json.Unmarshal(row.WatchWithUserIds, &e.watchList)
	if !row.CreatedAt.Valid {
		e.created = time.Time{}
	}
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
			if row, err := db.New(pool).GetFilmYearGenresByID(ctx, int32(*filmID)); err == nil {
				year = pgconv.Int4Ptr(row.Year)
				genres = filmjson.SliceFromJSON(row.Genres)
			}
		}
	} else if provider == "kinopoisk" {
		kpStr := strings.TrimPrefix(lookupKey, "kp:")
		if kp, err := strconv.Atoi(kpStr); err == nil {
			kpID = &kp
			if row, err := db.New(pool).GetFilmLookupByKinopoiskID(ctx, int32(kp)); err == nil {
				fid := int(row.ID)
				filmID = &fid
				title = row.Title
				year = pgconv.Int4Ptr(row.Year)
				poster = pgconv.TextPtr(row.PosterUrl)
				genres = filmjson.SliceFromJSON(row.Genres)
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
