package watchlist

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// LegacyCatalogItemResolution is metadata after resolving a legacy numeric catalog_item id stored as card_id.
type LegacyCatalogItemResolution struct {
	CanonicalCardID string
	FilmID          *int
	Title           string
	PosterURL       *string
	KinopoiskID     *int
}

// ParseLegacyCatalogItemCardID reports whether cardID is a legacy plain catalog_item.id string.
func ParseLegacyCatalogItemCardID(cardID string) (catalogItemID int, ok bool) {
	cardID = strings.TrimSpace(cardID)
	if cardID == "" {
		return 0, false
	}
	for _, r := range cardID {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	id, err := strconv.Atoi(cardID)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// ResolveLegacyCatalogItemCardID loads catalog/film data for a legacy numeric card_id.
func ResolveLegacyCatalogItemCardID(ctx context.Context, pool *pgxpool.Pool, cardID string) (LegacyCatalogItemResolution, error) {
	queries := db.New(pool)
	var zero LegacyCatalogItemResolution
	catalogItemID, ok := ParseLegacyCatalogItemCardID(cardID)
	if !ok {
		return zero, nil
	}
	catalogID32, err := safeint.Int32FromInt(catalogItemID)
	if err != nil {
		return zero, err
	}
	catalogRow, err := queries.GetCatalogItemProviderExternalFilmByID(ctx, catalogID32)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return zero, nil
		}
		return zero, err
	}
	provider := catalogRow.Provider
	externalID := catalogRow.ExternalID
	filmID := pgconv.Int4Ptr(catalogRow.FilmID)
	if provider != "kinopoisk" || strings.TrimSpace(externalID) == "" {
		return zero, nil
	}
	kp, err := strconv.Atoi(externalID)
	if err != nil || kp <= 0 {
		return zero, nil
	}
	res := LegacyCatalogItemResolution{
		CanonicalCardID: CardIDForKinopoisk(kp),
		FilmID:          filmID,
		KinopoiskID:     &kp,
	}
	if filmID != nil {
		if filmID32, convErr := safeint.Int32FromInt(*filmID); convErr == nil {
			if filmRow, err := queries.GetFilmTitlePosterByID(ctx, filmID32); err == nil {
				res.Title = filmRow.Title
				res.PosterURL = pgconv.TextPtr(filmRow.PosterUrl)
			}
		}
	}
	if res.Title == "" {
		if kp32, convErr := safeint.Int32FromInt(kp); convErr == nil {
			if filmRow, err := queries.GetFilmByKinopoiskID(ctx, kp32); err == nil {
				res.Title = filmRow.Title
				res.PosterURL = pgconv.TextPtr(filmRow.PosterUrl)
				if res.FilmID == nil {
					fid := int(filmRow.ID)
					res.FilmID = &fid
				}
			}
		}
	}
	if res.Title == "" {
		res.Title = fmt.Sprintf("Kinopoisk #%d", kp)
	}
	return res, nil
}
