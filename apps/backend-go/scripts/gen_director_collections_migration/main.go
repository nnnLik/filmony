// Generate goose SQL data migration from directors JSON manifests.
//
//	go run ./scripts/gen_director_collections_migration -json directors_five_kinopoisk.json -out db/migrations/...
//	go run ./scripts/gen_director_collections_migration -json directors_nine_enriched.json -mode restore -out db/migrations/...
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type seedFile struct {
	Directors []director `json:"directors"`
}

type director struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PersonID    int    `json:"person_id"`
	CoverURL    string `json:"cover_url"`
	Films       []film `json:"films"`
}

type film struct {
	KinopoiskID     int      `json:"kinopoisk_id"`
	Title           string   `json:"title"`
	Year            *int     `json:"year"`
	PosterURL       string   `json:"poster_url,omitempty"`
	Genres          []string `json:"genres,omitempty"`
	ShortDesc       *string  `json:"short_description"`
	Description     *string  `json:"description"`
	ImdbID          *string  `json:"imdb_id"`
	FilmLength      *int     `json:"film_length"`
	RatingKinopoisk *float64 `json:"rating_kinopoisk"`
}

func main() {
	outPath := flag.String("out", "", "output migration .sql path")
	jsonPath := flag.String("json", "scripts/gen_director_collections_migration/directors_five_kinopoisk.json", "seed JSON path")
	mode := flag.String("mode", "seed", "seed (collection+films) or restore (films+links+counts+progress only)")
	flag.Parse()
	if *outPath == "" {
		fmt.Fprintln(os.Stderr, "-out required")
		os.Exit(1)
	}
	restore := strings.EqualFold(*mode, "restore")
	root := "."
	if wd, err := os.Getwd(); err == nil && filepath.Base(wd) != "backend-go" {
		if _, err := os.Stat(filepath.Join(wd, "apps/backend-go")); err == nil {
			root = filepath.Join(wd, "apps/backend-go")
		}
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		if _, e2 := os.Stat("go.mod"); e2 == nil {
			root = "."
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, *jsonPath))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var data seedFile
	if err := json.Unmarshal(raw, &data); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var b strings.Builder
	b.WriteString("-- Director collection data migration. Regenerate via gen_director_collections_migration.\n")
	b.WriteString("-- +goose Up\n")
	b.WriteString("-- +goose StatementBegin\n\n")

	slugs := make([]string, 0, len(data.Directors))
	for _, dir := range data.Directors {
		slugs = append(slugs, dir.Slug)
		rows := sortedFilmRows(dir.Films)
		if !restore {
			fmt.Fprintf(&b, "-- %s\n", dir.Slug)
			fmt.Fprintf(&b, `INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES (%s, 'director', %s, %s, %s, %d, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;
`, q(dir.Slug), q(dir.Title), q(dir.Description), qNull(dir.CoverURL), dir.PersonID)
		} else {
			fmt.Fprintf(&b, "-- %s (%d films)\n", dir.Slug, len(rows))
		}

		kpIDs := make([]string, 0, len(rows))
		for _, r := range rows {
			kpIDs = append(kpIDs, fmt.Sprintf("%d", r.kp))
			writeFilmUpsert(&b, r.f, dir)
		}

		for sortOrder, r := range rows {
			fmt.Fprintf(&b, `
INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, %d
FROM collection c
JOIN film f ON f.kinopoisk_id = %d
WHERE c.slug = %s
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;
`, sortOrder, r.kp, q(dir.Slug))
		}

		if restore && len(kpIDs) > 0 {
			fmt.Fprintf(&b, `
DELETE FROM collection_film cf
USING collection c, film f
WHERE cf.collection_id = c.id
  AND cf.film_id = f.id
  AND c.slug = %s
  AND f.kinopoisk_id NOT IN (%s);
`, q(dir.Slug), strings.Join(kpIDs, ", "))
		}

		fmt.Fprintf(&b, `
UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = %s;

`, q(dir.Slug))
	}

	slugList := slugArr(slugs)
	if restore {
		fmt.Fprintf(&b, `
UPDATE user_collection_progress ucp
SET
  total_count = (
    SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = ucp.collection_id
  ),
  rated_count = (
    SELECT COUNT(DISTINCT cf.film_id)::int
    FROM collection_film cf
    JOIN user_card uc ON uc.film_id = cf.film_id AND uc.user_id = ucp.user_id
    WHERE cf.collection_id = ucp.collection_id
      AND uc.is_planned IS FALSE
      AND uc.rating >= 1
  ),
  completed_at = CASE
    WHEN (
      SELECT COUNT(DISTINCT cf.film_id)::int
      FROM collection_film cf
      JOIN user_card uc ON uc.film_id = cf.film_id AND uc.user_id = ucp.user_id
      WHERE cf.collection_id = ucp.collection_id
        AND uc.is_planned IS FALSE
        AND uc.rating >= 1
    ) >= (
      SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = ucp.collection_id
    )
    AND (SELECT COUNT(*) FROM collection_film cf WHERE cf.collection_id = ucp.collection_id) > 0
      THEN COALESCE(ucp.completed_at, NOW())
    ELSE NULL
  END
WHERE ucp.collection_id IN (
  SELECT id FROM collection WHERE kind = 'director' AND slug IN (%s)
);

`, strings.Join(slugList, ", "))
	} else {
		b.WriteString(`
-- Backfill user_collection_progress for users with rated cards in these collections.
INSERT INTO user_collection_progress (user_id, collection_id, rated_count, total_count, completed_at)
SELECT
  rated.user_id,
  rated.collection_id,
  rated.rated_count,
  totals.total_count,
  CASE
    WHEN ucp.completed_at IS NOT NULL THEN ucp.completed_at
    WHEN rated.rated_count >= totals.total_count AND totals.total_count > 0 THEN NOW()
    ELSE NULL
  END
FROM (
  SELECT cf.collection_id, uc.user_id,
    COUNT(DISTINCT cf.film_id)::int AS rated_count
  FROM collection_film cf
  JOIN collection c ON c.id = cf.collection_id
  JOIN user_card uc ON uc.film_id = cf.film_id
  WHERE c.slug = ANY ($slugs$)
    AND uc.is_planned IS FALSE
    AND uc.rating >= 1
  GROUP BY cf.collection_id, uc.user_id
) rated
JOIN (
  SELECT cf.collection_id, COUNT(*)::int AS total_count
  FROM collection_film cf
  JOIN collection c ON c.id = cf.collection_id
  WHERE c.slug = ANY ($slugs$)
  GROUP BY cf.collection_id
) totals ON totals.collection_id = rated.collection_id
LEFT JOIN user_collection_progress ucp
  ON ucp.user_id = rated.user_id AND ucp.collection_id = rated.collection_id
ON CONFLICT (user_id, collection_id) DO UPDATE SET
  rated_count = EXCLUDED.rated_count,
  total_count = EXCLUDED.total_count,
  completed_at = COALESCE(user_collection_progress.completed_at, EXCLUDED.completed_at);

`)
	}

	b.WriteString("\n-- +goose StatementEnd\n\n")
	b.WriteString("-- +goose Down\n")
	b.WriteString("-- +goose StatementBegin\n")
	if restore {
		b.WriteString("SELECT 1;\n")
	} else {
		fmt.Fprintf(&b, `
DELETE FROM user_collection_progress
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN (%s));
DELETE FROM collection_film
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN (%s));
DELETE FROM collection WHERE slug IN (%s);
`, strings.Join(slugList, ", "), strings.Join(slugList, ", "), strings.Join(slugList, ", "))
	}
	b.WriteString("-- +goose StatementEnd\n")

	out := strings.ReplaceAll(b.String(), "$slugs$", "ARRAY["+strings.Join(slugList, ", ")+"]")
	finishWrite(outPath, out)
}

func finishWrite(outPath *string, out string) {
	if err := os.WriteFile(*outPath, []byte(out), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", *outPath)
}

type filmRow struct {
	f  film
	kp int
}

func sortedFilmRows(films []film) []filmRow {
	rows := make([]filmRow, 0, len(films))
	for _, f := range films {
		rows = append(rows, filmRow{f: f, kp: f.KinopoiskID})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		yi, yj := 0, 0
		hi, hj := false, false
		if rows[i].f.Year != nil {
			yi, hi = *rows[i].f.Year, true
		}
		if rows[j].f.Year != nil {
			yj, hj = *rows[j].f.Year, true
		}
		if hi != hj {
			return hi && !hj
		}
		if hi && hj && yi != yj {
			return yi > yj
		}
		return rows[i].kp < rows[j].kp
	})
	return rows
}

func writeFilmUpsert(b *strings.Builder, f film, dir director) {
	yearSQL := "NULL"
	if f.Year != nil {
		yearSQL = fmt.Sprintf("%d", *f.Year)
	}
	genresSQL := genresJSON(f.Genres)
	shortSQL := qOptPtr(f.ShortDesc)
	descSQL := qOptPtr(f.Description)
	imdbSQL := qOptPtr(f.ImdbID)
	lenSQL := intOpt(f.FilmLength)
	ratingSQL := floatOpt(f.RatingKinopoisk)

	fmt.Fprintf(b, `
INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (%d, %s, %s, %s::json, %s, %s, %s, %s, %s, %s, %d, %s, %s)
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', %s, id FROM film WHERE kinopoisk_id = %d
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;
`,
		f.KinopoiskID, q(f.Title), yearSQL, genresSQL, qNull(f.PosterURL),
		shortSQL, descSQL, imdbSQL, lenSQL, ratingSQL,
		dir.PersonID, q(dir.Title), qNull(dir.CoverURL),
		q(fmt.Sprintf("%d", f.KinopoiskID)), f.KinopoiskID)
}

func genresJSON(genres []string) string {
	if len(genres) == 0 {
		return "'[]'"
	}
	raw, err := json.Marshal(genres)
	if err != nil {
		return "'[]'"
	}
	return q(string(raw))
}

func intOpt(v *int) string {
	if v == nil {
		return "NULL"
	}
	return fmt.Sprintf("%d", *v)
}

func floatOpt(v *float64) string {
	if v == nil {
		return "NULL"
	}
	return fmt.Sprintf("%g", *v)
}

func qOptPtr(s *string) string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return "NULL"
	}
	return q(*s)
}

func slugArr(slugs []string) []string {
	out := make([]string, len(slugs))
	for i, s := range slugs {
		out[i] = q(s)
	}
	return out
}

func q(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func qNull(s string) string {
	if s == "" {
		return "NULL"
	}
	return q(s)
}
