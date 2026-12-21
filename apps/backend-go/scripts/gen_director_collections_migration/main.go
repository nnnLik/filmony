// Generate goose SQL data migration from directors_five_kinopoisk.json.
//
//	go run ./scripts/gen_director_collections_migration -out db/migrations/20261221170000_seed_five_director_collections.sql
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
	KinopoiskID int    `json:"kinopoisk_id"`
	Title       string `json:"title"`
	Year        *int   `json:"year"`
	PosterURL   string `json:"poster_url,omitempty"`
}

func main() {
	outPath := flag.String("out", "", "output migration .sql path")
	jsonPath := flag.String("json", "scripts/gen_director_collections_migration/directors_five_kinopoisk.json", "seed JSON path")
	flag.Parse()
	if *outPath == "" {
		fmt.Fprintln(os.Stderr, "-out required")
		os.Exit(1)
	}
	root := "."
	if wd, err := os.Getwd(); err == nil && filepath.Base(wd) != "backend-go" {
		if _, err := os.Stat(filepath.Join(wd, "apps/backend-go")); err == nil {
			root = filepath.Join(wd, "apps/backend-go")
		}
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		// assume cwd is apps/backend-go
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
	b.WriteString("-- Seed director collections from JSON. Regenerate: go run ./scripts/gen_director_collections_migration -json <manifest> -out db/migrations/...\n")
	b.WriteString("-- +goose Up\n")
	b.WriteString("-- +goose StatementBegin\n\n")

	slugs := make([]string, 0, len(data.Directors))
	for _, dir := range data.Directors {
		slugs = append(slugs, dir.Slug)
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

		type row struct {
			f    film
			year int
			hasY bool
			kp   int
		}
		rows := make([]row, 0, len(dir.Films))
		for _, f := range dir.Films {
			r := row{f: f, kp: f.KinopoiskID}
			if f.Year != nil {
				r.year = *f.Year
				r.hasY = true
			}
			rows = append(rows, r)
		}
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].hasY != rows[j].hasY {
				return rows[i].hasY && !rows[j].hasY
			}
			if rows[i].hasY && rows[j].hasY && rows[i].year != rows[j].year {
				return rows[i].year > rows[j].year
			}
			return rows[i].kp < rows[j].kp
		})

		for _, r := range rows {
			f := r.f
			yearSQL := "NULL"
			if f.Year != nil {
				yearSQL = fmt.Sprintf("%d", *f.Year)
			}
			fmt.Fprintf(&b, `
INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (%d, %s, %s, '[]'::json, %s, %d, %s, %s)
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', %s, id FROM film WHERE kinopoisk_id = %d
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;
`,
				f.KinopoiskID, q(f.Title), yearSQL, qNull(f.PosterURL), dir.PersonID, q(dir.Title), qNull(dir.CoverURL),
				q(fmt.Sprintf("%d", f.KinopoiskID)), f.KinopoiskID)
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

		fmt.Fprintf(&b, `
UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = %s;

`, q(dir.Slug))
	}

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
	b.WriteString("-- +goose StatementEnd\n\n")
	b.WriteString("-- +goose Down\n")
	b.WriteString("-- +goose StatementBegin\n")
	slugList := make([]string, len(slugs))
	for i, s := range slugs {
		slugList[i] = q(s)
	}
	fmt.Fprintf(&b, `
DELETE FROM user_collection_progress
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN (%s));
DELETE FROM collection_film
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN (%s));
DELETE FROM collection WHERE slug IN (%s);
`, strings.Join(slugList, ", "), strings.Join(slugList, ", "), strings.Join(slugList, ", "))
	b.WriteString("\n-- +goose StatementEnd\n")

	// Replace slug array placeholder
	out := strings.ReplaceAll(b.String(), "$slugs$", "ARRAY["+strings.Join(slugList, ", ")+"]")

	if err := os.WriteFile(*outPath, []byte(out), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", *outPath)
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
