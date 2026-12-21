package collections

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/kinopoisk"
)

//go:embed seeddata/directors_five_kinopoisk.json
var directorsFiveKinopoiskJSON []byte

type directorsSeedFile struct {
	Directors []directorSeed `json:"directors"`
}

type directorSeed struct {
	Slug        string          `json:"slug"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	PersonID    int             `json:"person_id"`
	CoverURL    string          `json:"cover_url"`
	Films       []filmSeedEntry `json:"films"`
}

type filmSeedEntry struct {
	KinopoiskID int    `json:"kinopoisk_id"`
	Title       string `json:"title"`
	Year        *int   `json:"year"`
}

// SeedDirectorsOptions controls director collection seeding.
type SeedDirectorsOptions struct {
	DryRun bool
	Out    io.Writer
}

func loadDirectorsSeed() (directorsSeedFile, error) {
	var data directorsSeedFile
	if err := json.Unmarshal(directorsFiveKinopoiskJSON, &data); err != nil {
		return directorsSeedFile{}, fmt.Errorf("parse embedded directors seed: %w", err)
	}
	return data, nil
}

// SeedFiveDirectors upserts five director collections, films, membership, and backfills progress.
func SeedFiveDirectors(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, opts SeedDirectorsOptions) error {
	seed, err := loadDirectorsSeed()
	if err != nil {
		return err
	}
	out := opts.Out
	if out == nil {
		out = io.Discard
	}

	var kp *kinopoisk.Client
	if cfg.Kinopoisk.APIKey != "" && cfg.Kinopoisk.BaseURL != "" {
		kp = kinopoisk.NewClient(cfg.Kinopoisk.BaseURL, cfg.Kinopoisk.APIKey)
	}

	slugs := make([]string, 0, len(seed.Directors))
	for _, dir := range seed.Directors {
		slugs = append(slugs, dir.Slug)
		if err := seedDirectorCollection(ctx, pool, kp, dir, opts.DryRun, out); err != nil {
			return err
		}
	}

	if opts.DryRun {
		fmt.Fprintf(out, "dry-run: would backfill progress for %d director collections\n", len(slugs))
		return nil
	}
	return BackfillDirectorCollectionsProgress(ctx, pool, slugs, false, out)
}

func seedDirectorCollection(ctx context.Context, pool *pgxpool.Pool, kp *kinopoisk.Client, dir directorSeed, dryRun bool, out io.Writer) error {
	fmt.Fprintf(out, "collection %s (%s): %d manifest films\n", dir.Slug, dir.Title, len(dir.Films))

	if dryRun {
		for _, f := range dir.Films {
			fmt.Fprintf(out, "  film kinopoisk_id=%d title=%q year=%v\n", f.KinopoiskID, f.Title, f.Year)
		}
		fmt.Fprintf(out, "  upsert collection kind=director person_id=%d cover_url=%s\n", dir.PersonID, dir.CoverURL)
		return nil
	}

	var collectionID int
	err := pool.QueryRow(ctx, `
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ($1, 'director', $2, $3, $4, $5, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE
RETURNING id`, dir.Slug, dir.Title, dir.Description, nullIfEmpty(dir.CoverURL), dir.PersonID).Scan(&collectionID)
	if err != nil {
		return fmt.Errorf("upsert collection %s: %w", dir.Slug, err)
	}

	type resolvedFilm struct {
		filmID      int
		kinopoiskID int
		year        *int
	}
	resolved := make([]resolvedFilm, 0, len(dir.Films))
	for _, entry := range dir.Films {
		filmID, err := ensureFilm(ctx, pool, kp, dir, entry)
		if err != nil {
			return fmt.Errorf("film kp=%d in %s: %w", entry.KinopoiskID, dir.Slug, err)
		}
		var dbYear *int
		_ = pool.QueryRow(ctx, `SELECT year FROM film WHERE id = $1`, filmID).Scan(&dbYear)
		resolved = append(resolved, resolvedFilm{filmID: filmID, kinopoiskID: entry.KinopoiskID, year: dbYear})
	}

	sort.SliceStable(resolved, func(i, j int) bool {
		yi, yj := resolved[i].year, resolved[j].year
		switch {
		case yi == nil && yj == nil:
			return resolved[i].filmID < resolved[j].filmID
		case yi == nil:
			return false
		case yj == nil:
			return true
		default:
			if *yi != *yj {
				return *yi > *yj
			}
			return resolved[i].filmID < resolved[j].filmID
		}
	})

	for sortOrder, rf := range resolved {
		_, err := pool.Exec(ctx, `
INSERT INTO collection_film (collection_id, film_id, sort_order)
VALUES ($1, $2, $3)
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order`,
			collectionID, rf.filmID, sortOrder)
		if err != nil {
			return fmt.Errorf("upsert collection_film film_id=%d: %w", rf.filmID, err)
		}
	}

	_, err = pool.Exec(ctx, `
UPDATE collection
SET film_count = (SELECT COUNT(*)::int FROM collection_film WHERE collection_id = $1),
    content_updated_at = NOW()
WHERE id = $1`, collectionID)
	if err != nil {
		return fmt.Errorf("update collection counts %s: %w", dir.Slug, err)
	}

	var filmCount int
	_ = pool.QueryRow(ctx, `SELECT film_count FROM collection WHERE id = $1`, collectionID).Scan(&filmCount)
	fmt.Fprintf(out, "  seeded collection_id=%d film_count=%d\n", collectionID, filmCount)
	return nil
}

func ensureFilm(ctx context.Context, pool *pgxpool.Pool, kp *kinopoisk.Client, dir directorSeed, entry filmSeedEntry) (int, error) {
	var existingID int
	err := pool.QueryRow(ctx, `SELECT id FROM film WHERE kinopoisk_id = $1`, entry.KinopoiskID).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	dirKp := dir.PersonID
	dirName := dir.Title
	dirPoster := strPtrOrNil(dir.CoverURL)

	if kp != nil {
		payload, kpErr := kp.GetFilm(entry.KinopoiskID)
		time.Sleep(120 * time.Millisecond)
		if kpErr == nil {
			var filmID int
			genresJSON, _ := json.Marshal(payload.Genres)
			if len(payload.Genres) == 0 {
				genresJSON = []byte("[]")
			}
			err := pool.QueryRow(ctx, `
INSERT INTO film (
  kinopoisk_id, title, year, poster_url, genres, short_description, description, imdb_id,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  title = EXCLUDED.title,
  year = EXCLUDED.year,
  poster_url = EXCLUDED.poster_url,
  genres = EXCLUDED.genres,
  short_description = EXCLUDED.short_description,
  description = EXCLUDED.description,
  imdb_id = EXCLUDED.imdb_id,
  primary_director_kinopoisk_id = EXCLUDED.primary_director_kinopoisk_id,
  primary_director_name = EXCLUDED.primary_director_name,
  primary_director_poster_url = EXCLUDED.primary_director_poster_url
RETURNING id`,
				payload.KinopoiskID, payload.Title, payload.Year, payload.PosterURL, genresJSON,
				payload.ShortDescription, payload.Description, payload.ImdbID,
				dirKp, dirName, dirPoster,
			).Scan(&filmID)
			if err != nil {
				return 0, err
			}
			ext := strconv.Itoa(payload.KinopoiskID)
			_, err = pool.Exec(ctx, `
INSERT INTO catalog_item (provider, external_id, film_id)
VALUES ('kinopoisk', $1, $2)
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id`, ext, filmID)
			return filmID, err
		}
	}

	title := entry.Title
	if title == "" {
		title = fmt.Sprintf("film %d", entry.KinopoiskID)
	}
	var filmID int
	err = pool.QueryRow(ctx, `
INSERT INTO film (
  kinopoisk_id, title, year, genres,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES ($1,$2,$3,'[]'::json,$4,$5,$6)
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  title = EXCLUDED.title,
  year = COALESCE(EXCLUDED.year, film.year),
  primary_director_kinopoisk_id = EXCLUDED.primary_director_kinopoisk_id,
  primary_director_name = EXCLUDED.primary_director_name,
  primary_director_poster_url = EXCLUDED.primary_director_poster_url
RETURNING id`, entry.KinopoiskID, title, entry.Year, dirKp, dirName, dirPoster).Scan(&filmID)
	if err != nil {
		return 0, err
	}
	ext := strconv.Itoa(entry.KinopoiskID)
	_, err = pool.Exec(ctx, `
INSERT INTO catalog_item (provider, external_id, film_id)
VALUES ('kinopoisk', $1, $2)
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id`, ext, filmID)
	return filmID, err
}

// BackfillDirectorCollectionsProgress refreshes user_collection_progress for director collection slugs.
func BackfillDirectorCollectionsProgress(ctx context.Context, pool *pgxpool.Pool, slugs []string, dryRun bool, out io.Writer) error {
	if out == nil {
		out = io.Discard
	}
	if len(slugs) == 0 {
		seed, err := loadDirectorsSeed()
		if err != nil {
			return err
		}
		for _, d := range seed.Directors {
			slugs = append(slugs, d.Slug)
		}
	}

	for _, slug := range slugs {
		var collectionID int
		err := pool.QueryRow(ctx, `SELECT id FROM collection WHERE slug = $1`, slug).Scan(&collectionID)
		if err != nil {
			return fmt.Errorf("collection slug %q: %w", slug, err)
		}

		userIDs, err := listProgressBackfillUsers(ctx, pool, collectionID)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "backfill progress %s: %d users\n", slug, len(userIDs))
		if dryRun {
			continue
		}
		for _, userID := range userIDs {
			if err := refreshUserCollectionProgress(ctx, pool, userID, collectionID, false); err != nil {
				return fmt.Errorf("progress user=%s collection=%s: %w", userID, slug, err)
			}
		}
	}
	return nil
}

func listProgressBackfillUsers(ctx context.Context, pool *pgxpool.Pool, collectionID int) ([]uuid.UUID, error) {
	rows, err := pool.Query(ctx, `
SELECT DISTINCT user_id FROM (
  SELECT uc.user_id
  FROM collection_film cf
  JOIN user_card uc ON uc.film_id = cf.film_id
  WHERE cf.collection_id = $1
    AND uc.is_planned IS FALSE
    AND uc.rating >= 1
  UNION
  SELECT user_id FROM user_collection_progress WHERE collection_id = $1
) s`, collectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
