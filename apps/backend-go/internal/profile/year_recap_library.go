package profile

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/filmony/filmony/backend-go/internal/yearrecap"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const noProvider = "no_provider"

func filtersAllowYearRecapMerge(p ListCardsParams, genreLabel *string) bool {
	if p.FavoritesOnly || p.YearRecapsOnly {
		return false
	}
	return len(p.TagsAll) == 0 &&
		p.YearMin == nil && p.YearMax == nil &&
		p.Company == nil && p.MoodBefore == nil && p.MoodAfter == nil &&
		p.FilmTitle == nil && p.CategoryID == nil && p.CompletedOn == nil &&
		p.DirectorKinopoiskID == nil && p.ActorKinopoiskID == nil &&
		p.FranchiseKey == nil && genreLabel == nil
}

type recapLibraryItem struct {
	item   UserCardItem
	sortAt time.Time
}

func loadYearRecapLibraryItems(ctx context.Context, pool *pgxpool.Pool, ownerID, viewerID uuid.UUID, now time.Time) ([]recapLibraryItem, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	const q = `
SELECT year, is_hidden, library_listed_at, computed_at
FROM year_recap_snapshot
WHERE user_id = $1
ORDER BY year DESC`
	rows, err := pool.Query(ctx, q, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []recapLibraryItem
	for rows.Next() {
		var (
			year       int
			hidden     bool
			listedAt   *time.Time
			computedAt time.Time
		)
		if err := rows.Scan(&year, &hidden, &listedAt, &computedAt); err != nil {
			return nil, err
		}
		snap := yearrecap.LibrarySnapshot{
			UserID: ownerID, Year: year, IsHidden: hidden, ComputedAt: computedAt,
		}
		if listedAt != nil {
			snap.ListedAt = *listedAt
		}
		if !yearrecap.VisibleInLibrary(snap, viewerID) {
			continue
		}
		ok, err := yearrecap.IsEligible(ctx, pool, ownerID, year)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		title := yearrecap.DisplayTitle(year)
		ext := fmt.Sprintf("year-recap:%d", year)
		y := year
		items = append(items, recapLibraryItem{
			sortAt: yearrecap.ListedTimestamp(snap),
			item: UserCardItem{
				ID:              yearrecap.VirtualCardID(year),
				Provider:        noProvider,
				ExternalID:      &ext,
				FilmTitle:       title,
				FilmYear:        &y,
				ReleaseYear:     &y,
				DisplayTitle:    title,
				Rating:          0,
				Company:         "alone",
				MoodBefore:      "relax",
				MoodAfter:       "enjoyed",
				WatchNote:       "",
				CustomTags:      []string{},
				Category:        CardCategorySnippet{ID: 0, Name: defaultCategoryName},
				YearRecapYear:   &y,
				YearRecapPinned: yearrecap.IsSeasonPinned(year, now),
			},
		})
	}
	return items, rows.Err()
}

type sortableCard struct {
	item   UserCardItem
	sortAt time.Time
}

func mergeYearRecapsIntoRecentPage(recaps []recapLibraryItem, cards []sortableCard, limit int) []UserCardItem {
	if len(recaps) == 0 {
		n := len(cards)
		if n > limit {
			n = limit
		}
		out := make([]UserCardItem, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, cards[i].item)
		}
		return out
	}
	pinned := make([]UserCardItem, 0, len(recaps))
	unpinned := make([]sortableCard, 0, len(recaps))
	for _, r := range recaps {
		if r.item.YearRecapPinned {
			pinned = append(pinned, r.item)
		} else {
			unpinned = append(unpinned, sortableCard{item: r.item, sortAt: r.sortAt})
		}
	}
	if len(pinned) > 0 {
		merged := append(pinned, cardsToItems(cards)...)
		if len(merged) > limit {
			return merged[:limit]
		}
		return merged
	}
	pool := make([]sortableCard, 0, len(unpinned)+len(cards))
	pool = append(pool, unpinned...)
	pool = append(pool, cards...)
	sort.Slice(pool, func(i, j int) bool {
		if pool[i].sortAt.Equal(pool[j].sortAt) {
			return pool[i].item.ID > pool[j].item.ID
		}
		return pool[i].sortAt.After(pool[j].sortAt)
	})
	if len(pool) > limit {
		pool = pool[:limit]
	}
	return cardsToItems(pool)
}

func cardsToItems(cards []sortableCard) []UserCardItem {
	out := make([]UserCardItem, len(cards))
	for i, c := range cards {
		out[i] = c.item
	}
	return out
}
