package watchlist

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OverlapPartner matches WatchlistOverlapPartnerResponse.
type OverlapPartner struct {
	UserID      uuid.UUID `json:"user_id"`
	Slug        string    `json:"slug"`
	DisplayName *string   `json:"display_name"`
	AvatarURL   *string   `json:"avatar_url"`
}

// OverlapItem matches WatchlistOverlapItemResponse.
type OverlapItem struct {
	EntryID           int              `json:"entry_id"`
	Title             string           `json:"title"`
	PosterURL         *string          `json:"poster_url"`
	CardID            string           `json:"card_id"`
	FilmID            *int             `json:"film_id"`
	CatalogItemID     *int             `json:"catalog_item_id"`
	WatchWithUserIDs  []uuid.UUID      `json:"watch_with_user_ids"`
	Company           string           `json:"company"`
	WatchNote         string           `json:"watch_note"`
	Partners          []OverlapPartner `json:"partners"`
}

// OverlapListResponse matches WatchlistOverlapListResponse.
type OverlapListResponse struct {
	Items []OverlapItem `json:"items"`
}

type watchlistEntry struct {
	id                int
	cardID            string
	watchTag          string
	watchWithUserID   *uuid.UUID
	watchWithUserIDs  []uuid.UUID
	filmIDFromHydrate *int
	title             string
	posterURL         *string
}

// ListOverlaps lists watchlist titles the user shares with other community members.
func ListOverlaps(ctx context.Context, pool *pgxpool.Pool, actorUserID uuid.UUID, limit int) (OverlapListResponse, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	mutualIDs, err := loadOtherUserIDs(ctx, pool, actorUserID)
	if err != nil {
		return OverlapListResponse{}, err
	}
	if len(mutualIDs) == 0 {
		return OverlapListResponse{Items: []OverlapItem{}}, nil
	}

	entries, err := fetchOverlappingEntries(ctx, pool, actorUserID, mutualIDs, limit)
	if err != nil {
		return OverlapListResponse{}, err
	}
	if len(entries) == 0 {
		return OverlapListResponse{Items: []OverlapItem{}}, nil
	}

	cardIDs := make([]string, len(entries))
	for i, e := range entries {
		cardIDs[i] = e.cardID
	}
	partnersByCard, err := loadPartnersByCard(ctx, pool, mutualIDs, cardIDs)
	if err != nil {
		return OverlapListResponse{}, err
	}

	plannedByKey, err := loadPlannedCardIDsByKey(ctx, pool, actorUserID)
	if err != nil {
		return OverlapListResponse{}, err
	}
	plannedMeta, err := loadPlannedMeta(ctx, pool, actorUserID, plannedByKey)
	if err != nil {
		return OverlapListResponse{}, err
	}

	if err := hydrateKinopoiskEntries(ctx, pool, entries); err != nil {
		return OverlapListResponse{}, err
	}

	items := make([]OverlapItem, 0, len(entries))
	for _, entry := range entries {
		partners := partnersByCard[entry.cardID]
		if len(partners) == 0 {
			continue
		}
		meta := plannedMeta[entry.cardID]
		company := meta.company
		if company == "" {
			company = "alone"
		}
		items = append(items, OverlapItem{
			EntryID:          entry.id,
			Title:            entry.title,
			PosterURL:        entry.posterURL,
			CardID:           entry.cardID,
			FilmID:           entry.filmIDFromHydrate,
			CatalogItemID:    nil,
			WatchWithUserIDs: entry.watchWithUserIDs,
			Company:          company,
			WatchNote:        meta.watchNote,
			Partners:         partners,
		})
	}
	return OverlapListResponse{Items: items}, nil
}

func loadOtherUserIDs(ctx context.Context, pool *pgxpool.Pool, actorUserID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := pool.Query(ctx, `SELECT id FROM "user" WHERE id <> $1`, actorUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func fetchOverlappingEntries(ctx context.Context, pool *pgxpool.Pool, actorUserID uuid.UUID, mutualIDs []uuid.UUID, cap int) ([]watchlistEntry, error) {
	rows, err := pool.Query(ctx, `
SELECT we.id, we.card_id, we.watch_tag, we.watch_with_user_id, we.watch_with_user_ids
FROM watchlist_entry we
WHERE we.user_id = $1
  AND we.card_id IN (
    SELECT DISTINCT card_id FROM watchlist_entry WHERE user_id = ANY($2::uuid[])
  )
ORDER BY we.created_at DESC, we.id DESC
LIMIT $3`, actorUserID, mutualIDs, cap)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []watchlistEntry
	for rows.Next() {
		var e watchlistEntry
		var partnerIDsJSON []byte
		if err := rows.Scan(&e.id, &e.cardID, &e.watchTag, &e.watchWithUserID, &partnerIDsJSON); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(partnerIDsJSON, &e.watchWithUserIDs)
		e.watchWithUserIDs = partnerIDsFromEntry(e.watchWithUserID, e.watchWithUserIDs, actorUserID)
		out = append(out, e)
	}
	return out, rows.Err()
}

func partnerIDsFromEntry(legacy *uuid.UUID, raw []uuid.UUID, actorUserID uuid.UUID) []uuid.UUID {
	seen := map[uuid.UUID]struct{}{actorUserID: {}}
	var out []uuid.UUID
	for _, id := range raw {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if legacy != nil {
		if _, ok := seen[*legacy]; !ok {
			out = append(out, *legacy)
		}
	}
	return out
}

func loadPartnersByCard(ctx context.Context, pool *pgxpool.Pool, mutualIDs []uuid.UUID, cardIDs []string) (map[string][]OverlapPartner, error) {
	rows, err := pool.Query(ctx, `
SELECT we.card_id, u.id, u.profile_slug, u.display_name, u.photo_url
FROM watchlist_entry we
JOIN "user" u ON u.id = we.user_id
WHERE we.user_id = ANY($1::uuid[]) AND we.card_id = ANY($2::text[])
ORDER BY u.display_name NULLS LAST, u.profile_slug`, mutualIDs, cardIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]OverlapPartner{}
	seen := map[string]map[uuid.UUID]struct{}{}
	for rows.Next() {
		var cardID string
		var p OverlapPartner
		if err := rows.Scan(&cardID, &p.UserID, &p.Slug, &p.DisplayName, &p.AvatarURL); err != nil {
			return nil, err
		}
		if seen[cardID] == nil {
			seen[cardID] = map[uuid.UUID]struct{}{}
		}
		if _, dup := seen[cardID][p.UserID]; dup {
			continue
		}
		seen[cardID][p.UserID] = struct{}{}
		out[cardID] = append(out[cardID], p)
	}
	return out, rows.Err()
}

type plannedMeta struct {
	company   string
	watchNote string
}

// LoadPlannedUserCardIDsByKey maps watchlist card_id keys to planned user_card ids.
func LoadPlannedUserCardIDsByKey(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (map[string]int, error) {
	return loadPlannedCardIDsByKey(ctx, pool, userID)
}

func loadPlannedCardIDsByKey(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (map[string]int, error) {
	rows, err := pool.Query(ctx, `
SELECT id, provider, external_id, source_url
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id int
		var provider, externalID, sourceURL *string
		if err := rows.Scan(&id, &provider, &externalID, &sourceURL); err != nil {
			return nil, err
		}
		key := PlannedLookupKey(provider, externalID, sourceURL)
		if key != "" {
			out[key] = id
		}
	}
	return out, rows.Err()
}

// PlannedLookupKey maps a planned user_card row to the watchlist card_id key.
func PlannedLookupKey(provider, externalID, sourceURL *string) string {
	if provider != nil && externalID != nil {
		p := *provider
		e := *externalID
		if p == "kinopoisk" && e != "" {
			return "kp:" + e
		}
		if p == "rawg" && e != "" {
			return "rawg:" + e
		}
		if p == "youtube" && e != "" {
			return "youtube:" + e
		}
	}
	if sourceURL != nil && *sourceURL != "" {
		return *sourceURL
	}
	return ""
}

func loadPlannedMeta(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, plannedByKey map[string]int) (map[string]plannedMeta, error) {
	if len(plannedByKey) == 0 {
		return map[string]plannedMeta{}, nil
	}
	cardIDs := make([]int32, 0, len(plannedByKey))
	for _, id := range plannedByKey {
		cardIDs = append(cardIDs, int32(id))
	}
	rows, err := pool.Query(ctx, `
SELECT id, company, watch_note
FROM user_card
WHERE user_id = $1 AND id = ANY($2::int[]) AND is_planned IS TRUE`, userID, cardIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[int]plannedMeta{}
	for rows.Next() {
		var id int
		var company, watchNote string
		if err := rows.Scan(&id, &company, &watchNote); err != nil {
			return nil, err
		}
		byID[id] = plannedMeta{company: company, watchNote: watchNote}
	}
	out := map[string]plannedMeta{}
	for key, cardID := range plannedByKey {
		if meta, ok := byID[cardID]; ok {
			out[key] = meta
		}
	}
	return out, rows.Err()
}

func hydrateKinopoiskEntries(ctx context.Context, pool *pgxpool.Pool, entries []watchlistEntry) error {
	kpIDs := map[int][]int{}
	for i, e := range entries {
		if strings.HasPrefix(e.cardID, "kp:") {
			kp, err := strconv.Atoi(strings.TrimPrefix(e.cardID, "kp:"))
			if err == nil {
				kpIDs[kp] = append(kpIDs[kp], i)
			} else {
				entries[i].title = e.cardID
			}
		} else {
			entries[i].title = e.cardID
		}
	}
	if len(kpIDs) == 0 {
		return nil
	}
	kpList := make([]int32, 0, len(kpIDs))
	for kp := range kpIDs {
		kpList = append(kpList, int32(kp))
	}
	rows, err := pool.Query(ctx, `
SELECT kinopoisk_id, id, title, poster_url FROM film WHERE kinopoisk_id = ANY($1::int[])`, kpList)
	if err != nil {
		return err
	}
	defer rows.Close()
	filmsByKP := map[int]struct {
		id        int
		title     string
		posterURL *string
	}{}
	for rows.Next() {
		var kp, id int
		var title string
		var poster *string
		if err := rows.Scan(&kp, &id, &title, &poster); err != nil {
			return err
		}
		filmsByKP[kp] = struct {
			id        int
			title     string
			posterURL *string
		}{id: id, title: title, posterURL: poster}
	}
	for kp, idxs := range kpIDs {
		film, ok := filmsByKP[kp]
		for _, i := range idxs {
			if ok {
				entries[i].title = film.title
				entries[i].posterURL = film.posterURL
				fid := film.id
				entries[i].filmIDFromHydrate = &fid
			} else {
				entries[i].title = "Kinopoisk #" + strconv.Itoa(kp)
			}
		}
	}
	return rows.Err()
}