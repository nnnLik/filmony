package search

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CardHit struct {
	CardID             int       `json:"card_id"`
	Title              string    `json:"title"`
	Year               *int      `json:"year"`
	PosterURL          *string   `json:"poster_url"`
	Summary            *string   `json:"summary"`
	Rating             float64   `json:"rating"`
	AuthorProfileSlug  string    `json:"author_profile_slug"`
	AuthorDisplayName  *string   `json:"author_display_name"`
	AuthorUsername     *string   `json:"author_username"`
	AuthorID           uuid.UUID `json:"-"`
}

func SearchCatalogCards(ctx context.Context, pool *pgxpool.Pool, query string, limit int) ([]CardHit, error) {
	cap := limit
	if cap < 1 {
		cap = 1
	}
	if cap > 80 {
		cap = 80
	}
	pattern := "%" + EscapeILIKEPattern(query) + "%"
	const q = `
SELECT
  uc.id,
  uc.display_title,
  uc.display_cover_url,
  uc.display_summary,
  uc.rating,
  u.profile_slug,
  u.display_name,
  u.username,
  u.id AS author_id,
  f.title AS film_title,
  f.year AS film_year,
  f.poster_url AS film_poster,
  f.short_description,
  f.description,
  g.released AS game_released
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE (
  f.title ILIKE $1 ESCAPE '\'
  OR uc.display_title ILIKE $1 ESCAPE '\'
)
ORDER BY uc.created_at DESC, uc.id DESC
LIMIT $2`
	rows, err := pool.Query(ctx, q, pattern, cap)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CardHit
	for rows.Next() {
		var (
			cardID                                    int
			displayTitle, displayCover, displaySummary *string
			rating                                    float64
			profileSlug                               string
			displayName, username                     *string
			authorID                                  uuid.UUID
			filmTitle, filmPoster, shortDesc, desc    *string
			filmYear                                  *int
			gameReleased                              *string
		)
		if err := rows.Scan(
			&cardID, &displayTitle, &displayCover, &displaySummary, &rating,
			&profileSlug, &displayName, &username, &authorID,
			&filmTitle, &filmYear, &filmPoster, &shortDesc, &desc, &gameReleased,
		); err != nil {
			return nil, err
		}
		title := strings.TrimSpace(ptrStr(displayTitle))
		if title == "" && filmTitle != nil {
			title = strings.TrimSpace(*filmTitle)
		}
		if title == "" {
			title = "Untitled"
		}
		var poster *string
		if displayCover != nil {
			if s := strings.TrimSpace(*displayCover); s != "" {
				poster = &s
			}
		}
		if poster == nil && filmPoster != nil && *filmPoster != "" {
			poster = filmPoster
		}
		var summary *string
		if displaySummary != nil {
			if s := strings.TrimSpace(*displaySummary); s != "" {
				summary = &s
			}
		}
		if summary == nil && shortDesc != nil {
			if s := strings.TrimSpace(*shortDesc); s != "" {
				summary = &s
			}
		}
		if summary == nil && desc != nil {
			if s := strings.TrimSpace(*desc); s != "" {
				summary = &s
			}
		}
		year := filmYear
		if year == nil && gameReleased != nil && len(*gameReleased) >= 4 {
			// game year from released string (YYYY-MM-DD) — match python universal_release_year_date simplified
			if y, ok := parseYearPrefix(*gameReleased); ok {
				year = &y
			}
		}
		out = append(out, CardHit{
			CardID:            cardID,
			Title:             title,
			Year:              year,
			PosterURL:         poster,
			Summary:           summary,
			Rating:            rating,
			AuthorProfileSlug: profileSlug,
			AuthorDisplayName: displayName,
			AuthorUsername:    username,
			AuthorID:          authorID,
		})
	}
	if out == nil {
		out = []CardHit{}
	}
	return out, rows.Err()
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func parseYearPrefix(s string) (int, bool) {
	if len(s) < 4 {
		return 0, false
	}
	var y int
	for i := 0; i < 4; i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		y = y*10 + int(c-'0')
	}
	return y, true
}