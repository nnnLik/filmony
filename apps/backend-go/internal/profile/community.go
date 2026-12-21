package profile

import (
	"context"
	"math"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

func isContrarian(userRating float64, avg *float64, ratingsCount int) bool {
	if ratingsCount < 3 || avg == nil {
		return false
	}
	return math.Abs(userRating-*avg) >= 4.0
}

func attachCommunityFields(
	ctx context.Context,
	pool *pgxpool.Pool,
	items []UserCardItem,
	viewerID, ownerID uuid.UUID,
) error {
	includeContrarian := viewerID == ownerID
	filmStats := map[int]catalog.CommunityStats{}
	catalogStats := map[int]catalog.CommunityStats{}
	for _, it := range items {
		if it.YearRecapYear != nil {
			continue
		}
		if it.CatalogItemID != nil {
			if _, ok := catalogStats[*it.CatalogItemID]; !ok {
				st, err := statsForCatalogItem(ctx, pool, *it.CatalogItemID)
				if err != nil {
					return err
				}
				catalogStats[*it.CatalogItemID] = st
			}
			continue
		}
		if it.FilmID != nil {
			if _, ok := filmStats[*it.FilmID]; !ok {
				st, err := catalog.StatsForFilmID(ctx, pool, *it.FilmID)
				if err != nil {
					return err
				}
				filmStats[*it.FilmID] = st
			}
		}
	}
	for i := range items {
		it := &items[i]
		var st catalog.CommunityStats
		if it.CatalogItemID != nil {
			st = catalogStats[*it.CatalogItemID]
		} else if it.FilmID != nil {
			st = filmStats[*it.FilmID]
		}
		it.CommunityAvgRating = st.AvgRating
		it.IsContrarian = false
		if includeContrarian {
			it.IsContrarian = isContrarian(it.Rating, st.AvgRating, st.RatingsCount)
		}
	}
	return nil
}

func statsForCatalogItem(ctx context.Context, pool *pgxpool.Pool, catalogItemID int) (catalog.CommunityStats, error) {
	links, err := db.New(pool).GetCatalogItemLinks(ctx, int32(catalogItemID))
	if err != nil {
		return catalog.CommunityStats{}, err
	}
	filmID := pgconv.Int4Ptr(links.FilmID)
	if filmID == nil {
		return catalog.CommunityStats{}, nil
	}
	return catalog.StatsForFilmID(ctx, pool, *filmID)
}
