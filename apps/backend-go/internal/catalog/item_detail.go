package catalog

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrCatalogItemNotFound when catalog_item row is missing or broken.
var ErrCatalogItemNotFound = errors.New("catalog item not found")

// ItemDetail matches CatalogItemDetailResponse.
type ItemDetail struct {
	CatalogItemID    int      `json:"catalog_item_id"`
	Provider         string   `json:"provider"`
	ExternalID       string   `json:"external_id"`
	Kind             string   `json:"kind"`
	Title            string   `json:"title"`
	Year             *int     `json:"year"`
	PosterURL        *string  `json:"poster_url"`
	ShortDescription *string  `json:"short_description"`
	Description      *string  `json:"description"`
	FilmID           *int     `json:"film_id"`
	GameID           *int     `json:"game_id"`
	Genres           []string `json:"genres"`
}

// GetItemDetail loads persisted catalog metadata for films and games.
func GetItemDetail(ctx context.Context, pool *pgxpool.Pool, catalogItemID int) (ItemDetail, error) {
	var provider, externalID string
	var filmID, gameID *int
	err := pool.QueryRow(ctx, `
SELECT provider, external_id, film_id, game_id FROM catalog_item WHERE id = $1`, catalogItemID).
		Scan(&provider, &externalID, &filmID, &gameID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ItemDetail{}, ErrCatalogItemNotFound
		}
		return ItemDetail{}, err
	}

	if filmID != nil {
		var title string
		var year *int
		var poster, shortDesc, desc *string
		var genres []string
		err = pool.QueryRow(ctx, `
SELECT title, year, poster_url, short_description, description, genres FROM film WHERE id = $1`, *filmID).
			Scan(&title, &year, &poster, &shortDesc, &desc, &genres)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ItemDetail{}, ErrCatalogItemNotFound
			}
			return ItemDetail{}, err
		}
		if genres == nil {
			genres = []string{}
		}
		fid := *filmID
		return ItemDetail{
			CatalogItemID:    catalogItemID,
			Provider:         provider,
			ExternalID:       externalID,
			Kind:             "film",
			Title:            title,
			Year:             year,
			PosterURL:        poster,
			ShortDescription: shortDesc,
			Description:      desc,
			FilmID:           &fid,
			GameID:           nil,
			Genres:           genres,
		}, nil
	}

	if gameID != nil {
		var name, released, bgImage, description *string
		err = pool.QueryRow(ctx, `
SELECT name, released, background_image, description FROM game WHERE id = $1`, *gameID).
			Scan(&name, &released, &bgImage, &description)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ItemDetail{}, ErrCatalogItemNotFound
			}
			return ItemDetail{}, err
		}
		title := "Игра"
		if name != nil && strings.TrimSpace(*name) != "" {
			title = strings.TrimSpace(*name)
		}
		year := parseReleasedYear(released)
		shortDesc := gameShortDescription(description)
		gid := *gameID
		return ItemDetail{
			CatalogItemID:    catalogItemID,
			Provider:         provider,
			ExternalID:       externalID,
			Kind:             "game",
			Title:            title,
			Year:             year,
			PosterURL:        bgImage,
			ShortDescription: shortDesc,
			Description:      description,
			FilmID:           nil,
			GameID:           &gid,
			Genres:           []string{},
		}, nil
	}

	return ItemDetail{}, ErrCatalogItemNotFound
}

func parseReleasedYear(released *string) *int {
	if released == nil || len(*released) < 4 {
		return nil
	}
	y, err := strconv.Atoi((*released)[:4])
	if err != nil {
		return nil
	}
	return &y
}

func gameShortDescription(description *string) *string {
	if description == nil {
		return nil
	}
	text := strings.TrimSpace(*description)
	if text == "" {
		return nil
	}
	if len(text) <= 280 {
		return &text
	}
	trunc := strings.TrimSpace(text[:277]) + "…"
	return &trunc
}