package watchlist

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	var zero LegacyCatalogItemResolution
	catalogItemID, ok := ParseLegacyCatalogItemCardID(cardID)
	if !ok {
		return zero, nil
	}
	var provider, externalID string
	var filmID *int
	err := pool.QueryRow(ctx, `
SELECT provider, external_id, film_id FROM catalog_item WHERE id = $1`, catalogItemID).Scan(&provider, &externalID, &filmID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return zero, nil
		}
		return zero, err
	}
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
		var title string
		var poster *string
		if err := pool.QueryRow(ctx, `
SELECT title, poster_url FROM film WHERE id = $1`, *filmID).Scan(&title, &poster); err == nil {
			res.Title = title
			res.PosterURL = poster
		}
	}
	if res.Title == "" {
		var fid int
		var title string
		var poster *string
		if err := pool.QueryRow(ctx, `
SELECT id, title, poster_url FROM film WHERE kinopoisk_id = $1`, kp).Scan(&fid, &title, &poster); err == nil {
			res.Title = title
			res.PosterURL = poster
			if res.FilmID == nil {
				res.FilmID = &fid
			}
		}
	}
	if res.Title == "" {
		res.Title = fmt.Sprintf("Kinopoisk #%d", kp)
	}
	return res, nil
}
