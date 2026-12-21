package search

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

type CardHit struct {
	CardID            int       `json:"card_id"`
	Title             string    `json:"title"`
	Year              *int      `json:"year"`
	PosterURL         *string   `json:"poster_url"`
	Summary           *string   `json:"summary"`
	Rating            float64   `json:"rating"`
	AuthorProfileSlug string    `json:"author_profile_slug"`
	AuthorDisplayName *string   `json:"author_display_name"`
	AuthorUsername    *string   `json:"author_username"`
	AuthorID          uuid.UUID `json:"-"`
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
	rows, err := db.New(pool).SearchCatalogCardsByILIKEPattern(ctx, db.SearchCatalogCardsByILIKEPatternParams{
		LikeEscape: []byte(pattern),
		Limit:      int32(cap),
	})
	if err != nil {
		return nil, err
	}

	var out []CardHit
	for _, r := range rows {
		displayTitle := pgconv.TextPtr(r.DisplayTitle)
		displayCover := pgconv.TextPtr(r.DisplayCoverUrl)
		displaySummary := pgconv.TextPtr(r.DisplaySummary)
		filmTitle := pgconv.TextPtr(r.FilmTitle)
		filmPoster := pgconv.TextPtr(r.FilmPoster)
		shortDesc := pgconv.TextPtr(r.ShortDescription)
		desc := pgconv.TextPtr(r.Description)
		gameReleased := pgconv.TextPtr(r.GameReleased)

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
		year := pgconv.Int4Ptr(r.FilmYear)
		if year == nil && gameReleased != nil && len(*gameReleased) >= 4 {
			if y, ok := parseYearPrefix(*gameReleased); ok {
				year = &y
			}
		}
		out = append(out, CardHit{
			CardID:            int(r.ID),
			Title:             title,
			Year:              year,
			PosterURL:         poster,
			Summary:           summary,
			Rating:            r.Rating,
			AuthorProfileSlug: r.ProfileSlug,
			AuthorDisplayName: pgconv.TextPtr(r.DisplayName),
			AuthorUsername:    pgconv.TextPtr(r.Username),
			AuthorID:          pgconv.FromUUID(r.AuthorID),
		})
	}
	if out == nil {
		out = []CardHit{}
	}
	return out, nil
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
