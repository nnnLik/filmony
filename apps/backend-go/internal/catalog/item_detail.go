package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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
	queries := db.New(pool)
	catalogID32, err := safeint.Int32FromInt(catalogItemID)
	if err != nil {
		return ItemDetail{}, err
	}
	links, err := queries.GetCatalogItemLinks(ctx, catalogID32)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ItemDetail{}, ErrCatalogItemNotFound
		}
		return ItemDetail{}, err
	}
	filmID := pgconv.Int4Ptr(links.FilmID)
	gameID := pgconv.Int4Ptr(links.GameID)

	if filmID != nil {
		filmID32, err := safeint.Int32FromInt(*filmID)
		if err != nil {
			return ItemDetail{}, err
		}
		film, err := queries.GetFilmCatalogDetailByID(ctx, filmID32)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ItemDetail{}, ErrCatalogItemNotFound
			}
			return ItemDetail{}, err
		}
		var genres []string
		if len(film.Genres) > 0 {
			_ = json.Unmarshal(film.Genres, &genres)
		}
		if genres == nil {
			genres = []string{}
		}
		fid := *filmID
		return ItemDetail{
			CatalogItemID:    catalogItemID,
			Provider:         links.Provider,
			ExternalID:       links.ExternalID,
			Kind:             "film",
			Title:            film.Title,
			Year:             pgconv.Int4Ptr(film.Year),
			PosterURL:        pgconv.TextPtr(film.PosterUrl),
			ShortDescription: pgconv.TextPtr(film.ShortDescription),
			Description:      pgconv.TextPtr(film.Description),
			FilmID:           &fid,
			GameID:           nil,
			Genres:           genres,
		}, nil
	}

	if gameID != nil {
		gameID32, err := safeint.Int32FromInt(*gameID)
		if err != nil {
			return ItemDetail{}, err
		}
		game, err := queries.GetGameCatalogDetailByID(ctx, gameID32)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ItemDetail{}, ErrCatalogItemNotFound
			}
			return ItemDetail{}, err
		}
		title := "Игра"
		if game.Name.Valid && strings.TrimSpace(game.Name.String) != "" {
			title = strings.TrimSpace(game.Name.String)
		}
		year := parseReleasedYear(pgconv.TextPtr(game.Released))
		shortDesc := GameShortDescription(pgconv.TextPtr(game.Description))
		gid := *gameID
		return ItemDetail{
			CatalogItemID:    catalogItemID,
			Provider:         links.Provider,
			ExternalID:       links.ExternalID,
			Kind:             "game",
			Title:            title,
			Year:             year,
			PosterURL:        pgconv.TextPtr(game.BackgroundImage),
			ShortDescription: shortDesc,
			Description:      pgconv.TextPtr(game.Description),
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
