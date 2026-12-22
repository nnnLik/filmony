package watchlist

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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
	EntryID          int              `json:"entry_id"`
	Title            string           `json:"title"`
	PosterURL        *string          `json:"poster_url"`
	CardID           string           `json:"card_id"`
	FilmID           *int             `json:"film_id"`
	CatalogItemID    *int             `json:"catalog_item_id"`
	WatchWithUserIDs []uuid.UUID      `json:"watch_with_user_ids"`
	Company          string           `json:"company"`
	WatchNote        string           `json:"watch_note"`
	Partners         []OverlapPartner `json:"partners"`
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
	rows, err := db.New(pool).ListOtherUserIDsExcept(ctx, pgconv.UUID(actorUserID))
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, id := range rows {
		ids = append(ids, pgconv.FromUUID(id))
	}
	return ids, nil
}

func fetchOverlappingEntries(ctx context.Context, pool *pgxpool.Pool, actorUserID uuid.UUID, mutualIDs []uuid.UUID, cap int) ([]watchlistEntry, error) {
	limit32, err := safeint.Int32FromInt(cap)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListOverlappingWatchlistEntries(ctx, db.ListOverlappingWatchlistEntriesParams{
		UserID:  pgconv.UUID(actorUserID),
		Column2: pgconv.UUIDs(mutualIDs),
		Limit:   limit32,
	})
	if err != nil {
		return nil, err
	}
	var out []watchlistEntry
	for _, r := range rows {
		var e watchlistEntry
		e.id = int(r.ID)
		e.cardID = r.CardID
		e.watchTag = r.WatchTag
		if r.WatchWithUserID.Valid {
			id := pgconv.FromUUID(r.WatchWithUserID)
			e.watchWithUserID = &id
		}
		_ = json.Unmarshal(r.WatchWithUserIds, &e.watchWithUserIDs)
		e.watchWithUserIDs = partnerIDsFromEntry(e.watchWithUserID, e.watchWithUserIDs, actorUserID)
		out = append(out, e)
	}
	return out, nil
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
	rows, err := db.New(pool).ListWatchlistPartnersByCardIDs(ctx, db.ListWatchlistPartnersByCardIDsParams{
		Column1: pgconv.UUIDs(mutualIDs),
		Column2: cardIDs,
	})
	if err != nil {
		return nil, err
	}
	out := map[string][]OverlapPartner{}
	seen := map[string]map[uuid.UUID]struct{}{}
	for _, r := range rows {
		cardID := r.CardID
		p := OverlapPartner{
			UserID:      pgconv.FromUUID(r.ID),
			Slug:        r.ProfileSlug,
			DisplayName: pgconv.TextPtr(r.DisplayName),
			AvatarURL:   pgconv.TextPtr(r.PhotoUrl),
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
	return out, nil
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
	rows, err := db.New(pool).ListPlannedUserCardLookupKeys(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, r := range rows {
		provider := &r.Provider
		externalID := pgconv.TextPtr(r.ExternalID)
		sourceURL := pgconv.TextPtr(r.SourceUrl)
		key := PlannedLookupKey(provider, externalID, sourceURL)
		if key != "" {
			out[key] = int(r.ID)
		}
	}
	return out, nil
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
	cardIDInts := make([]int, 0, len(plannedByKey))
	for _, id := range plannedByKey {
		cardIDInts = append(cardIDInts, id)
	}
	cardIDs, err := safeint.Int32s(cardIDInts)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListPlannedUserCardMetaByCardIDs(ctx, db.ListPlannedUserCardMetaByCardIDsParams{
		UserID:  pgconv.UUID(userID),
		Column2: cardIDs,
	})
	if err != nil {
		return nil, err
	}
	byID := map[int]plannedMeta{}
	for _, r := range rows {
		byID[int(r.ID)] = plannedMeta{company: r.Company, watchNote: r.WatchNote}
	}
	out := map[string]plannedMeta{}
	for key, cardID := range plannedByKey {
		if meta, ok := byID[cardID]; ok {
			out[key] = meta
		}
	}
	return out, nil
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
	kpInts := make([]int, 0, len(kpIDs))
	for kp := range kpIDs {
		kpInts = append(kpInts, kp)
	}
	kpList, err := safeint.Int32s(kpInts)
	if err != nil {
		return err
	}
	rows, err := db.New(pool).ListFilmsByKinopoiskIDs(ctx, kpList)
	if err != nil {
		return err
	}
	filmsByKP := map[int]struct {
		id        int
		title     string
		posterURL *string
	}{}
	for _, r := range rows {
		kp := int(r.KinopoiskID)
		filmsByKP[kp] = struct {
			id        int
			title     string
			posterURL *string
		}{id: int(r.ID), title: r.Title, posterURL: pgconv.TextPtr(r.PosterUrl)}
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
	return nil
}
