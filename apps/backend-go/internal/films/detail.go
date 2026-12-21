package films

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/franchises"
)

// ErrFilmNotFound when film row is missing.
var ErrFilmNotFound = errors.New("film not found")

// AwardBadge matches FilmAwardBadgeResponse.
type AwardBadge struct {
	Kind         string `json:"kind"`
	CeremonyYear int    `json:"ceremony_year"`
}

// Detail matches FilmResponse.
type Detail struct {
	ID                         int                  `json:"id"`
	KinopoiskID                int                  `json:"kinopoisk_id"`
	Genres                     []string             `json:"genres"`
	PrimaryDirectorKinopoiskID *int                 `json:"primary_director_kinopoisk_id"`
	PrimaryDirectorName        *string              `json:"primary_director_name"`
	PrimaryDirectorPosterURL   *string              `json:"primary_director_poster_url"`
	PrimaryDirectorTmdbID      *int                 `json:"primary_director_tmdb_id"`
	ImdbID                     *string              `json:"imdb_id"`
	TmdbID                     *int                 `json:"tmdb_id"`
	FranchiseKey               *string              `json:"franchise_key"`
	FranchiseLabel             *string              `json:"franchise_label"`
	Title                      string               `json:"title"`
	Year                       *int                 `json:"year"`
	PosterURL                  *string              `json:"poster_url"`
	ShortDescription           *string              `json:"short_description"`
	Description                *string              `json:"description"`
	FilmLength                 *int                 `json:"film_length"`
	Slogan                     *string              `json:"slogan"`
	RatingKinopoisk            *float64             `json:"rating_kinopoisk"`
	RatingImdb                 *float64             `json:"rating_imdb"`
	RatingAgeLimits            *string              `json:"rating_age_limits"`
	TmdbRecommendations        []RecommendationItem `json:"tmdb_recommendations"`
	TrailerYoutubeURL          *string              `json:"trailer_youtube_url"`
	WatchProvidersRu           []string             `json:"watch_providers_ru"`
	MyCardID                   *int                 `json:"my_card_id"`
	AwardBadges                []AwardBadge         `json:"award_badges"`
}

// GetDetail loads film by id and builds API response fields.
func GetDetail(ctx context.Context, pool *pgxpool.Pool, filmID int, viewerID uuid.UUID) (Detail, error) {
	var d Detail
	var snapshot []byte
	err := pool.QueryRow(ctx, `
SELECT id, kinopoisk_id, genres, primary_director_kinopoisk_id, primary_director_name,
       primary_director_poster_url, primary_director_tmdb_id, imdb_id, tmdb_id, franchise_key,
       title, year, poster_url, short_description, description, film_length, slogan,
       rating_kinopoisk, rating_imdb, rating_age_limits, tmdb_detail_snapshot_json
FROM film WHERE id = $1`, filmID).Scan(
		&d.ID, &d.KinopoiskID, &d.Genres, &d.PrimaryDirectorKinopoiskID, &d.PrimaryDirectorName,
		&d.PrimaryDirectorPosterURL, &d.PrimaryDirectorTmdbID, &d.ImdbID, &d.TmdbID, &d.FranchiseKey,
		&d.Title, &d.Year, &d.PosterURL, &d.ShortDescription, &d.Description, &d.FilmLength, &d.Slogan,
		&d.RatingKinopoisk, &d.RatingImdb, &d.RatingAgeLimits, &snapshot,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, ErrFilmNotFound
	}
	if err != nil {
		return Detail{}, err
	}
	if d.Genres == nil {
		d.Genres = []string{}
	}

	myCardID, err := cards.MyCardIDForLinkedFilm(ctx, pool, viewerID, filmID)
	if err != nil {
		return Detail{}, err
	}
	d.MyCardID = myCardID

	if d.FranchiseKey != nil && strings.TrimSpace(*d.FranchiseKey) != "" {
		label, err := franchises.ResolveLabel(ctx, pool, *d.FranchiseKey)
		if err != nil {
			return Detail{}, err
		}
		d.FranchiseLabel = &label
	}

	d.AwardBadges, err = listAwardBadges(ctx, pool, filmID)
	if err != nil {
		return Detail{}, err
	}

	d.TrailerYoutubeURL = extractYouTubeTrailerURL(snapshot)
	d.WatchProvidersRu = extractRUWatchProviderNames(snapshot)
	d.TmdbRecommendations, err = resolveTmdbRecommendations(ctx, pool, snapshot)
	if err != nil {
		return Detail{}, err
	}

	return d, nil
}

func listAwardBadges(ctx context.Context, pool *pgxpool.Pool, filmID int) ([]AwardBadge, error) {
	rows, err := pool.Query(ctx, `
SELECT kind, ceremony_year FROM film_award_badge WHERE film_id = $1 ORDER BY ceremony_year, kind`, filmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AwardBadge
	for rows.Next() {
		var b AwardBadge
		if err := rows.Scan(&b.Kind, &b.CeremonyYear); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if out == nil {
		out = []AwardBadge{}
	}
	return out, rows.Err()
}

func resolveTmdbRecommendations(ctx context.Context, pool *pgxpool.Pool, snapshot []byte) ([]RecommendationItem, error) {
	entries := extractTmdbRecommendationEntries(snapshot, 6)
	if len(entries) == 0 {
		return []RecommendationItem{}, nil
	}

	tmdbIDs := []int32{}
	for _, e := range entries {
		if e.tmdbID != nil {
			tmdbIDs = append(tmdbIDs, int32(*e.tmdbID))
		}
	}
	filmsByTmdb := map[int]int{}
	if len(tmdbIDs) > 0 {
		rows, err := pool.Query(ctx, `SELECT id, tmdb_id FROM film WHERE tmdb_id = ANY($1::int[])`, tmdbIDs)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var fid, tid int
			if err := rows.Scan(&fid, &tid); err != nil {
				return nil, err
			}
			filmsByTmdb[tid] = fid
		}
	}

	unresolved := []string{}
	for _, e := range entries {
		if e.tmdbID != nil {
			if _, ok := filmsByTmdb[*e.tmdbID]; ok {
				continue
			}
		}
		unresolved = append(unresolved, e.title)
	}
	filmsByTitle := map[string]int{}
	if len(unresolved) > 0 {
		lowers := make([]string, len(unresolved))
		for i, t := range unresolved {
			lowers[i] = strings.ToLower(strings.TrimSpace(t))
		}
		rows, err := pool.Query(ctx, `SELECT id, title FROM film WHERE lower(title) = ANY($1::text[])`, lowers)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var fid int
			var title string
			if err := rows.Scan(&fid, &title); err != nil {
				return nil, err
			}
			key := strings.ToLower(strings.TrimSpace(title))
			if key != "" {
				if _, ok := filmsByTitle[key]; !ok {
					filmsByTitle[key] = fid
				}
			}
		}
	}

	out := make([]RecommendationItem, 0, len(entries))
	for _, e := range entries {
		var filmID *int
		if e.tmdbID != nil {
			if fid, ok := filmsByTmdb[*e.tmdbID]; ok {
				filmID = &fid
			}
		}
		if filmID == nil {
			if fid, ok := filmsByTitle[strings.ToLower(strings.TrimSpace(e.title))]; ok {
				filmID = &fid
			}
		}
		inCatalog := filmID != nil
		out = append(out, RecommendationItem{
			Title:     e.title,
			FilmID:    filmID,
			InCatalog: inCatalog,
		})
	}
	return out, nil
}
