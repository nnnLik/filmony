package profile

import (
	"context"
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

var (
	ErrSelfDuel           = errors.New("cannot duel yourself")
	ErrTargetDuelDisabled = errors.New("taste duel is disabled for this user")
)

// TasteDuelSetting is GET/PATCH /api/me/taste-duel.
type TasteDuelSetting struct {
	Enabled bool `json:"enabled"`
}

// TasteDuelControversialFilm is the shared title with the largest rating gap.
type TasteDuelControversialFilm struct {
	Title       string  `json:"title"`
	PosterURL   *string `json:"poster_url"`
	MyRating    float64 `json:"my_rating"`
	TheirRating float64 `json:"their_rating"`
	FilmID      *int    `json:"film_id"`
	MyCardID    int     `json:"my_card_id"`
	TheirCardID int     `json:"their_card_id"`
}

// TasteDuelResult is GET /api/profile/duel/{targetUserID}.
type TasteDuelResult struct {
	MatchPercent      int                         `json:"match_percent"`
	SharedFilmsCount  int                         `json:"shared_films_count"`
	ControversialFilm *TasteDuelControversialFilm `json:"controversial_film"`
	MyPalette         []string                    `json:"my_palette"`
	TheirPalette      []string                    `json:"their_palette"`
}

type duelCard struct {
	cardID          int
	filmID          *int
	catalogID       *int
	rating          float64
	favorite        bool
	title           string
	posterURL       string
	paletteDominant *string
	paletteAccent   *string
	paletteMuted    *string
}

// GetTasteDuelSetting returns the current user's opt-in. Missing row is off.
func GetTasteDuelSetting(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (TasteDuelSetting, error) {
	enabled, err := loadTasteDuelEnabled(ctx, pool, userID)
	if err != nil {
		return TasteDuelSetting{}, err
	}
	return TasteDuelSetting{Enabled: enabled}, nil
}

// SetTasteDuelSetting upserts the current user's opt-in.
func SetTasteDuelSetting(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, enabled bool) (TasteDuelSetting, error) {
	err := db.New(pool).UpsertUserTasteDuel(ctx, db.UpsertUserTasteDuelParams{
		UserID: pgconv.UUID(userID), Enabled: enabled,
	})
	if err != nil {
		return TasteDuelSetting{}, err
	}
	return TasteDuelSetting{Enabled: enabled}, nil
}

func loadTasteDuelEnabled(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (bool, error) {
	raw, err := db.New(pool).GetUserTasteDuelEnabled(ctx, pgconv.UUID(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return raw, nil
}

// TasteDuel compares the viewer's taste with a target user who opted in.
func TasteDuel(ctx context.Context, pool *pgxpool.Pool, viewerID, targetID uuid.UUID) (TasteDuelResult, error) {
	empty := TasteDuelResult{MyPalette: []string{}, TheirPalette: []string{}}
	if viewerID == targetID {
		return empty, ErrSelfDuel
	}
	if _, err := db.New(pool).UserExistsByID(ctx, pgconv.UUID(targetID)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return empty, ErrNotFound
		}
		return empty, err
	}
	enabled, err := loadTasteDuelEnabled(ctx, pool, targetID)
	if err != nil {
		return empty, err
	}
	if !enabled {
		return empty, ErrTargetDuelDisabled
	}
	mine, err := loadDuelCards(ctx, pool, viewerID)
	if err != nil {
		return empty, err
	}
	theirs, err := loadDuelCards(ctx, pool, targetID)
	if err != nil {
		return empty, err
	}
	similarity, shared := titleKeyJaccard(ratedSnaps(mine), ratedSnaps(theirs))
	return TasteDuelResult{
		MatchPercent:      MatchPercentFromJaccard(similarity),
		SharedFilmsCount:  shared,
		ControversialFilm: pickControversialFilm(mine, theirs),
		MyPalette:         favoritePalette(mine),
		TheirPalette:      favoritePalette(theirs),
	}, nil
}

func loadDuelCards(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]duelCard, error) {
	rows, err := db.New(pool).ListTasteDuelCardsByUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, err
	}
	out := make([]duelCard, 0, len(rows))
	for _, row := range rows {
		out = append(out, duelCard{
			cardID: int(row.ID), filmID: pgconv.Int4Ptr(row.FilmID), catalogID: pgconv.Int4Ptr(row.CatalogItemID),
			rating: row.Rating, favorite: row.IsFavorite, title: row.Title, posterURL: row.PosterUrl,
			paletteDominant: pgconv.TextPtr(row.PaletteDominant),
			paletteAccent:   pgconv.TextPtr(row.PaletteAccent),
			paletteMuted:    pgconv.TextPtr(row.PaletteMuted),
		})
	}
	return out, nil
}

func ratedSnaps(cards []duelCard) []cardSnap {
	out := make([]cardSnap, 0, len(cards))
	for _, c := range cards {
		if c.rating < 1 {
			continue
		}
		out = append(out, cardSnap{
			filmID: c.filmID, catalogID: c.catalogID, rating: c.rating, favorite: c.favorite,
			tags: map[string]struct{}{},
		})
	}
	return out
}

// titleKeyJaccard reuses taste-peer title keys: catalog_item_id else film_id.
func titleKeyJaccard(mine, theirs []cardSnap) (similarity float64, shared int) {
	a, b := map[string]struct{}{}, map[string]struct{}{}
	for _, s := range mine {
		if k := titleKey(s); k != "" {
			a[k] = struct{}{}
		}
	}
	for _, s := range theirs {
		if k := titleKey(s); k != "" {
			b[k] = struct{}{}
		}
	}
	return jaccard(a, b), overlapCount(a, b)
}

func overlapCount(a, b map[string]struct{}) int {
	n := 0
	for k := range a {
		if _, ok := b[k]; ok {
			n++
		}
	}
	return n
}

// MatchPercentFromJaccard converts a 0..1 similarity_score to a 0..100 percent.
func MatchPercentFromJaccard(similarity float64) int {
	return int(math.Round(similarity * 100))
}

// TitleKeyJaccardFromKeys is the unit-testable Jaccard helper over title keys.
func TitleKeyJaccardFromKeys(mine, theirs []string) (similarity float64, shared int) {
	a, b := map[string]struct{}{}, map[string]struct{}{}
	for _, k := range mine {
		if k != "" {
			a[k] = struct{}{}
		}
	}
	for _, k := range theirs {
		if k != "" {
			b[k] = struct{}{}
		}
	}
	return jaccard(a, b), overlapCount(a, b)
}

func pickControversialFilm(mine, theirs []duelCard) *TasteDuelControversialFilm {
	theirByKey := map[string]duelCard{}
	for _, c := range theirs {
		if c.rating < 1 {
			continue
		}
		if k := titleKey(cardSnap{filmID: c.filmID, catalogID: c.catalogID}); k != "" {
			theirByKey[k] = c
		}
	}
	var best *TasteDuelControversialFilm
	bestDelta := -1.0
	bestKey := ""
	for _, c := range mine {
		if c.rating < 1 {
			continue
		}
		k := titleKey(cardSnap{filmID: c.filmID, catalogID: c.catalogID})
		if k == "" {
			continue
		}
		other, ok := theirByKey[k]
		if !ok {
			continue
		}
		delta := math.Abs(c.rating - other.rating)
		if best == nil || delta > bestDelta || (delta == bestDelta && k < bestKey) {
			film := controversialFromPair(c, other)
			best = &film
			bestDelta = delta
			bestKey = k
		}
	}
	return best
}

func controversialFromPair(mine, theirs duelCard) TasteDuelControversialFilm {
	title := mine.title
	if title == "" {
		title = theirs.title
	}
	var poster *string
	if mine.posterURL != "" {
		p := mine.posterURL
		poster = &p
	} else if theirs.posterURL != "" {
		p := theirs.posterURL
		poster = &p
	}
	filmID := mine.filmID
	if filmID == nil {
		filmID = theirs.filmID
	}
	return TasteDuelControversialFilm{
		Title: title, PosterURL: poster, MyRating: mine.rating, TheirRating: theirs.rating,
		FilmID: filmID, MyCardID: mine.cardID, TheirCardID: theirs.cardID,
	}
}

func favoritePalette(cards []duelCard) []string {
	out := []string{}
	seen := map[string]struct{}{}
	for _, c := range cards {
		if !c.favorite {
			continue
		}
		for _, col := range []*string{c.paletteDominant, c.paletteAccent, c.paletteMuted} {
			if col == nil || *col == "" {
				continue
			}
			if _, ok := seen[*col]; ok {
				continue
			}
			seen[*col] = struct{}{}
			out = append(out, *col)
		}
	}
	return out
}
