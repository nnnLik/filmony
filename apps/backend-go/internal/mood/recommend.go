package mood

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// ErrUnknownMood is returned when mood is not laugh|think|scare.
var ErrUnknownMood = errors.New("unknown mood")

// Palette is optional poster colors.
type Palette struct {
	Dominant *string `json:"dominant"`
	Accent   *string `json:"accent"`
	Muted    *string `json:"muted"`
}

// Item is one mood recommendation.
type Item struct {
	FilmID     int      `json:"film_id"`
	Title      string   `json:"title"`
	Year       *int     `json:"year"`
	PosterURL  *string  `json:"poster_url"`
	Palette    *Palette `json:"palette"`
	FilmonyAvg float64  `json:"filmony_avg"`
	Source     string   `json:"source"`
}

// Recommend returns watchlist matches first, then catalog fill.
func Recommend(ctx context.Context, queries *db.Queries, userID uuid.UUID, moodName string, limit int) ([]Item, error) {
	genres := Genres(moodName)
	if len(genres) == 0 {
		return nil, ErrUnknownMood
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 10 {
		limit = 10
	}
	limit32, err := safeint.Int32FromInt(limit)
	if err != nil {
		return nil, err
	}

	watchRows, err := queries.ListMoodWatchlistFilms(ctx, db.ListMoodWatchlistFilmsParams{
		UserID:  pgconv.UUID(userID),
		Column2: genres,
		Limit:   limit32,
	})
	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, 10)
	seen := make([]int32, 0, 10)
	for _, row := range watchRows {
		items = append(items, Item{
			FilmID:     int(row.ID),
			Title:      row.Title,
			Year:       pgconv.Int4Ptr(row.Year),
			PosterURL:  pgconv.TextPtr(row.PosterUrl),
			Palette:    paletteOf(row.PaletteDominant, row.PaletteAccent, row.PaletteMuted),
			FilmonyAvg: row.FilmonyAvg,
			Source:     "watchlist",
		})
		seen = append(seen, row.ID)
	}
	if len(items) >= int(limit32) {
		return items, nil
	}

	remain32, err := safeint.Int32FromInt(limit - len(items))
	if err != nil {
		return nil, err
	}
	catalogRows, err := queries.ListMoodCatalogFilms(ctx, db.ListMoodCatalogFilmsParams{
		Column1: genres,
		Column2: seen,
		UserID:  pgconv.UUID(userID),
		Limit:   remain32,
	})
	if err != nil {
		return nil, err
	}
	for _, row := range catalogRows {
		items = append(items, Item{
			FilmID:     int(row.ID),
			Title:      row.Title,
			Year:       pgconv.Int4Ptr(row.Year),
			PosterURL:  pgconv.TextPtr(row.PosterUrl),
			Palette:    paletteOf(row.PaletteDominant, row.PaletteAccent, row.PaletteMuted),
			FilmonyAvg: row.FilmonyAvg,
			Source:     "catalog",
		})
	}
	return items, nil
}

func paletteOf(dominant, accent, muted pgtype.Text) *Palette {
	d := pgconv.TextPtr(dominant)
	a := pgconv.TextPtr(accent)
	m := pgconv.TextPtr(muted)
	if d == nil && a == nil && m == nil {
		return nil
	}
	return &Palette{Dominant: d, Accent: a, Muted: m}
}
