package films

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/filmpalette"
	"github.com/filmony/filmony/backend-go/internal/franchises"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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
	PaletteDominant            *string              `json:"palette_dominant"`
	PaletteAccent              *string              `json:"palette_accent"`
	PaletteMuted               *string              `json:"palette_muted"`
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
	queries := db.New(pool)
	filmID32, err := safeint.Int32FromInt(filmID)
	if err != nil {
		return Detail{}, err
	}
	row, err := queries.GetFilmDetailByID(ctx, filmID32)
	if errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, ErrFilmNotFound
	}
	if err != nil {
		return Detail{}, err
	}
	var d Detail
	d.ID = int(row.ID)
	d.KinopoiskID = int(row.KinopoiskID)
	if len(row.Genres) > 0 {
		_ = json.Unmarshal(row.Genres, &d.Genres)
	}
	if d.Genres == nil {
		d.Genres = []string{}
	}
	d.PrimaryDirectorKinopoiskID = pgconv.Int4Ptr(row.PrimaryDirectorKinopoiskID)
	d.PrimaryDirectorName = pgconv.TextPtr(row.PrimaryDirectorName)
	d.PrimaryDirectorPosterURL = pgconv.TextPtr(row.PrimaryDirectorPosterUrl)
	d.PrimaryDirectorTmdbID = pgconv.Int4Ptr(row.PrimaryDirectorTmdbID)
	d.ImdbID = pgconv.TextPtr(row.ImdbID)
	d.TmdbID = pgconv.Int4Ptr(row.TmdbID)
	d.FranchiseKey = pgconv.TextPtr(row.FranchiseKey)
	d.Title = row.Title
	d.Year = pgconv.Int4Ptr(row.Year)
	d.PosterURL = pgconv.TextPtr(row.PosterUrl)
	if palettes, palErr := filmpalette.LoadByFilmIDs(ctx, queries, []int{filmID}); palErr == nil {
		if pal, ok := palettes[filmID]; ok {
			d.PaletteDominant = pal.Dominant
			d.PaletteAccent = pal.Accent
			d.PaletteMuted = pal.Muted
		} else if d.PosterURL != nil {
			filmpalette.EnsureAsync(pool, filmID, *d.PosterURL)
		}
	}
	d.ShortDescription = pgconv.TextPtr(row.ShortDescription)
	d.Description = pgconv.TextPtr(row.Description)
	d.FilmLength = pgconv.Int4Ptr(row.FilmLength)
	d.Slogan = pgconv.TextPtr(row.Slogan)
	d.RatingKinopoisk = float8Ptr(row.RatingKinopoisk)
	d.RatingImdb = float8Ptr(row.RatingImdb)
	d.RatingAgeLimits = pgconv.TextPtr(row.RatingAgeLimits)
	snapshot := row.TmdbDetailSnapshotJson

	myCardID, err := cards.MyCardIDForLinkedFilm(ctx, queries, viewerID, filmID)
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
	filmID32, err := safeint.Int32FromInt(filmID)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListFilmAwardBadgesByFilmID(ctx, filmID32)
	if err != nil {
		return nil, err
	}
	out := make([]AwardBadge, 0, len(rows))
	for _, r := range rows {
		out = append(out, AwardBadge{Kind: r.Kind, CeremonyYear: int(r.CeremonyYear)})
	}
	if out == nil {
		out = []AwardBadge{}
	}
	return out, nil
}

func float8Ptr(f pgtype.Float8) *float64 {
	if !f.Valid {
		return nil
	}
	v := f.Float64
	return &v
}

func resolveTmdbRecommendations(ctx context.Context, pool *pgxpool.Pool, snapshot []byte) ([]RecommendationItem, error) {
	entries := extractTmdbRecommendationEntries(snapshot, 6)
	if len(entries) == 0 {
		return []RecommendationItem{}, nil
	}

	var tmdbIDInts []int
	for _, e := range entries {
		if e.tmdbID != nil {
			tmdbIDInts = append(tmdbIDInts, *e.tmdbID)
		}
	}
	tmdbIDs, err := safeint.Int32s(tmdbIDInts)
	if err != nil {
		return nil, err
	}
	filmsByTmdb := map[int]int{}
	if len(tmdbIDs) > 0 {
		rows, err := db.New(pool).ListFilmIDsByTmdbIDs(ctx, tmdbIDs)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			if !r.TmdbID.Valid {
				continue
			}
			filmsByTmdb[int(r.TmdbID.Int32)] = int(r.ID)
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
		rows, err := db.New(pool).ListFilmIDsByLowerTitles(ctx, lowers)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			key := strings.ToLower(strings.TrimSpace(r.Title))
			if key != "" {
				if _, ok := filmsByTitle[key]; !ok {
					filmsByTitle[key] = int(r.ID)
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
