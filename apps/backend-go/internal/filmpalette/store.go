package filmpalette

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

const ensurePaletteTimeout = 6 * time.Second

var ensureInflight sync.Map

// Stored is a cached film palette loaded from Postgres.
type Stored struct {
	FilmID    int
	Dominant  *string
	Accent    *string
	Muted     *string
	PosterURL *string
}

// LoadByFilmIDs returns palette rows keyed by film id. Missing ids are omitted.
func LoadByFilmIDs(ctx context.Context, queries *db.Queries, filmIDs []int) (map[int]Stored, error) {
	if len(filmIDs) == 0 {
		return map[int]Stored{}, nil
	}
	ids32, err := pgconv.Int32s(filmIDs)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListFilmPalettesByIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}
	out := make(map[int]Stored, len(rows))
	for _, row := range rows {
		fid := int(row.ID)
		out[fid] = Stored{
			FilmID:    fid,
			Dominant:  pgconv.TextPtr(row.PaletteDominant),
			Accent:    pgconv.TextPtr(row.PaletteAccent),
			Muted:     pgconv.TextPtr(row.PaletteMuted),
			PosterURL: pgconv.TextPtr(row.PosterUrl),
		}
	}
	return out, nil
}

// EnsureAsync fetches and persists a palette in the background when posterURL is usable.
// Duplicate in-flight work for the same film id is skipped.
func EnsureAsync(pool *pgxpool.Pool, filmID int, posterURL string) {
	posterURL = strings.TrimSpace(posterURL)
	if posterURL == "" || !AllowPosterURL(posterURL) {
		return
	}
	if _, loaded := ensureInflight.LoadOrStore(filmID, struct{}{}); loaded {
		return
	}
	go func(fid int, url string) {
		defer func() {
			ensureInflight.Delete(fid)
			_ = recover()
		}()

		ctx, cancel := context.WithTimeout(context.Background(), ensurePaletteTimeout)
		defer cancel()

		pal, err := FetchAndExtract(ctx, url)
		if err != nil {
			return
		}

		id32, err := safeint.Int32FromInt(fid)
		if err != nil {
			return
		}

		_ = db.New(pool).UpdateFilmPalette(ctx, db.UpdateFilmPaletteParams{
			ID:              id32,
			PaletteDominant: pgtype.Text{String: pal.Dominant, Valid: true},
			PaletteAccent:   pgtype.Text{String: pal.Accent, Valid: true},
			PaletteMuted:    pgtype.Text{String: pal.Muted, Valid: true},
		})
	}(filmID, posterURL)
}

// AttachMap builds JSON-friendly palette fields; values are nil when absent.
func AttachMap(dominant, accent, muted *string) map[string]any {
	return map[string]any{
		"palette_dominant": dominant,
		"palette_accent":   accent,
		"palette_muted":    muted,
	}
}
