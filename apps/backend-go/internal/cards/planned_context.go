package cards

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/watchlist"
)

type plannedContext struct {
	entryID  *int
	partners []PlannedPartner
}

type plannedAnchor struct {
	cardID       int
	ownerID      uuid.UUID
	wlCardID     string
	filmID       *int
	catalogID    *int
	provider     string
	displayTitle string
	partnerIDs   []uuid.UUID
}

func watchlistCardIDFromRow(r loadedRow) string {
	if r.kpID != nil && *r.kpID > 0 && (r.provider == "kinopoisk" || r.provider == "") {
		return watchlist.CardIDForKinopoisk(*r.kpID)
	}
	if r.externalID != nil && r.provider == "youtube" && *r.externalID != "" {
		return watchlist.CardIDForYoutube(*r.externalID)
	}
	if r.externalID != nil && r.provider == "rawg" && *r.externalID != "" {
		return watchlist.CardIDForRawg(*r.externalID)
	}
	return watchlist.PlannedLookupKey(&r.provider, r.externalID, r.sourceURL)
}

func loadPlannedContexts(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries, rows []loadedRow) (map[int]plannedContext, error) {
	out := map[int]plannedContext{}
	var anchors []plannedAnchor
	for _, r := range rows {
		if !r.isPlanned {
			continue
		}
		wlID := watchlistCardIDFromRow(r)
		if wlID == "" {
			continue
		}
		row, err := queries.GetWatchlistEntryByUserAndCardID(ctx, db.GetWatchlistEntryByUserAndCardIDParams{
			UserID: pgconv.UUID(r.userID),
			CardID: wlID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return nil, err
		}
		var partnerIDs []uuid.UUID
		_ = json.Unmarshal(row.WatchWithUserIds, &partnerIDs)
		display := ""
		if r.displayTitle != nil {
			display = strings.TrimSpace(*r.displayTitle)
		}
		fid := r.filmID
		cid := r.catItem
		eid := int(row.ID)
		anchors = append(anchors, plannedAnchor{
			cardID: r.id, ownerID: r.userID, wlCardID: wlID,
			filmID: fid, catalogID: cid, provider: r.provider, displayTitle: display,
			partnerIDs: partnerIDs,
		})
		out[r.id] = plannedContext{entryID: &eid, partners: []PlannedPartner{}}
		if len(partnerIDs) == 0 {
			continue
		}
	}
	if len(anchors) == 0 {
		return out, nil
	}
	allPartners := map[uuid.UUID]struct{}{}
	for _, a := range anchors {
		for _, pid := range a.partnerIDs {
			allPartners[pid] = struct{}{}
		}
	}
	partnerList := make([]uuid.UUID, 0, len(allPartners))
	for pid := range allPartners {
		partnerList = append(partnerList, pid)
	}
	profiles := loadPartnerProfiles(ctx, queries, partnerList)
	partnerCards, err := loadPartnerCardsForAnchors(ctx, pool, partnerList)
	if err != nil {
		return nil, err
	}
	for _, a := range anchors {
		partners := make([]PlannedPartner, 0, len(a.partnerIDs))
		for _, pid := range a.partnerIDs {
			prof, ok := profiles[pid]
			if !ok {
				continue
			}
			pc := pickPartnerCard(partnerCards[pid], a)
			pp := PlannedPartner{
				ID: pid, ProfileSlug: prof.profileSlug,
				Username: prof.username, FirstName: prof.firstName, LastName: prof.lastName,
				PhotoURL: prof.photoURL, DisplayName: prof.displayName,
				HasRated: false, Rating: nil, RatedUserCardID: nil, PlannedUserCardID: nil,
			}
			if pc != nil {
				if pc.isPlanned {
					id := pc.id
					pp.PlannedUserCardID = &id
				} else if pc.rating >= 1 {
					pp.HasRated = true
					r := pc.rating
					pp.Rating = &r
					id := pc.id
					pp.RatedUserCardID = &id
				}
			}
			partners = append(partners, pp)
		}
		ctxItem := out[a.cardID]
		ctxItem.partners = partners
		out[a.cardID] = ctxItem
	}
	return out, nil
}

type partnerProfile struct {
	profileSlug string
	username    *string
	firstName   *string
	lastName    *string
	photoURL    *string
	displayName *string
}

func loadPartnerProfiles(ctx context.Context, queries *db.Queries, ids []uuid.UUID) map[uuid.UUID]partnerProfile {
	out := map[uuid.UUID]partnerProfile{}
	for _, id := range ids {
		row, err := queries.GetUserProfileRowByID(ctx, pgconv.UUID(id))
		if err != nil {
			continue
		}
		out[id] = partnerProfile{
			profileSlug: row.ProfileSlug,
			username:    pgconv.TextPtr(row.Username),
			firstName:   pgconv.TextPtr(row.FirstName),
			lastName:    pgconv.TextPtr(row.LastName),
			photoURL:    pgconv.TextPtr(row.PhotoUrl),
			displayName: pgconv.TextPtr(row.DisplayName),
		}
	}
	return out
}

type partnerCardRow struct {
	id        int
	rating    float64
	isPlanned bool
	filmID    *int
	catalogID *int
	provider  string
	title     string
}

func loadPartnerCardsForAnchors(ctx context.Context, pool *pgxpool.Pool, partnerIDs []uuid.UUID) (map[uuid.UUID][]partnerCardRow, error) {
	if len(partnerIDs) == 0 {
		return map[uuid.UUID][]partnerCardRow{}, nil
	}
	rows, err := pool.Query(ctx, `
SELECT uc.user_id, uc.id, uc.rating, uc.is_planned, uc.film_id, uc.catalog_item_id, COALESCE(uc.provider, ''),
       COALESCE(NULLIF(uc.display_title, ''), '')
FROM user_card uc
WHERE uc.user_id = ANY($1::uuid[])`, partnerIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID][]partnerCardRow{}
	for rows.Next() {
		var uid uuid.UUID
		var r partnerCardRow
		var filmID, catID *int
		if err := rows.Scan(&uid, &r.id, &r.rating, &r.isPlanned, &filmID, &catID, &r.provider, &r.title); err != nil {
			return nil, err
		}
		r.filmID = filmID
		r.catalogID = catID
		out[uid] = append(out[uid], r)
	}
	return out, rows.Err()
}

func pickPartnerCard(cards []partnerCardRow, a plannedAnchor) *partnerCardRow {
	var rated, planned *partnerCardRow
	for i := range cards {
		c := &cards[i]
		if !titleMatches(a, c) {
			continue
		}
		if c.isPlanned {
			if planned == nil {
				planned = c
			}
		} else if c.rating >= 1 {
			if rated == nil || c.id > rated.id {
				rated = c
			}
		}
	}
	if rated != nil {
		return rated
	}
	return planned
}

func titleMatches(a plannedAnchor, c *partnerCardRow) bool {
	if a.filmID != nil && c.filmID != nil && *a.filmID == *c.filmID {
		return true
	}
	if a.catalogID != nil && c.catalogID != nil && *a.catalogID == *c.catalogID {
		return true
	}
	if a.filmID == nil && a.catalogID == nil && a.provider == "no_provider" {
		at := strings.ToLower(strings.TrimSpace(a.displayTitle))
		ct := strings.ToLower(strings.TrimSpace(c.title))
		return at != "" && at == ct
	}
	if a.provider == "youtube" && c.provider == "youtube" && a.displayTitle != "" {
		return strings.EqualFold(a.displayTitle, c.title)
	}
	return false
}

func loadAwardBadgesByFilmIDs(ctx context.Context, queries *db.Queries, filmIDs []int32) (map[int][]any, error) {
	if len(filmIDs) == 0 {
		return map[int][]any{}, nil
	}
	rows, err := queries.ListFilmAwardBadgesByFilmIDs(ctx, filmIDs)
	if err != nil {
		return nil, err
	}
	out := map[int][]any{}
	for _, row := range rows {
		fid := int(row.FilmID)
		out[fid] = append(out[fid], map[string]any{
			"kind":          row.Kind,
			"ceremony_year": row.CeremonyYear,
		})
	}
	return out, nil
}

// ObjectKeyFromAudioURL extracts a RustFS object key from a stored card audio URL.
func ObjectKeyFromAudioURL(raw string) (string, bool) {
	for _, prefix := range []string{audioPrefix, legacyAudioPrefix} {
		idx := strings.Index(raw, prefix)
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(raw[idx:])
		if !IsSafeMediaKey(key) {
			return "", false
		}
		return strings.TrimLeft(key, "/"), true
	}
	return "", false
}
