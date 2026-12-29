package profile

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/filmpalette"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

type cardRow struct {
	id, catID                                                       int
	provider, company, moodB, moodA, watch                          string
	externalID, displayTitle, audio                                 *string
	filmID, kpID, dirKp, catItem                                    *int
	genres                                                          []string
	dirName, filmTitle, poster, cover, gameReleased, gameBackground *string
	filmYear                                                        *int
	rating                                                          float64
	isFavorite                                                      bool
	completed, favoriteMarked                                       *time.Time
}

func applyCardsCursor(p ListCardsParams, args *[]any, argn *int, order *string) (string, error) {
	cur := strings.TrimSpace(p.Cursor)
	if cur == "" {
		return "", nil
	}
	if p.FavoritesOnly {
		if p.Sort == "rating_desc" || p.Sort == "rating_asc" {
			desc := p.Sort == "rating_desc"
			r, cid, ok := decodeRatingCursor(cur, desc)
			if !ok {
				return "", ErrInvalidCursor
			}
			*args = append(*args, r, cid)
			a, b := *argn, *argn+1
			*argn += 2
			if desc {
				*order = ` ORDER BY uc.rating DESC, uc.id DESC`
				return fmt.Sprintf(` AND (uc.rating < $%d OR (uc.rating = $%d AND uc.id < $%d))`, a, a, b), nil
			}
			*order = ` ORDER BY uc.rating ASC, uc.id ASC`
			return fmt.Sprintf(` AND (uc.rating > $%d OR (uc.rating = $%d AND uc.id > $%d))`, a, a, b), nil
		}
		ts, cid, ok := decodeFavCursor(cur)
		if !ok {
			return "", ErrInvalidCursor
		}
		*args = append(*args, ts, cid)
		a, b := *argn, *argn+1
		*argn += 2
		*order = ` ORDER BY uc.favorite_marked_at DESC, uc.id DESC`
		return fmt.Sprintf(` AND (uc.favorite_marked_at < $%d OR (uc.favorite_marked_at = $%d AND uc.id < $%d))`, a, a, b), nil
	}
	switch p.Sort {
	case "rating_desc":
		r, cid, ok := decodeRatingCursor(cur, true)
		if !ok {
			return "", ErrInvalidCursor
		}
		*args = append(*args, r, cid)
		a, b := *argn, *argn+1
		*argn += 2
		*order = ` ORDER BY uc.rating DESC, uc.id DESC`
		return fmt.Sprintf(` AND (uc.rating < $%d OR (uc.rating = $%d AND uc.id < $%d))`, a, a, b), nil
	case "rating_asc":
		r, cid, ok := decodeRatingCursor(cur, false)
		if !ok {
			return "", ErrInvalidCursor
		}
		*args = append(*args, r, cid)
		a, b := *argn, *argn+1
		*argn += 2
		*order = ` ORDER BY uc.rating ASC, uc.id ASC`
		return fmt.Sprintf(` AND (uc.rating > $%d OR (uc.rating = $%d AND uc.id > $%d))`, a, a, b), nil
	default:
		ts, cid, nullable, ok := decodeRecentCursor(cur)
		if !ok {
			return "", ErrInvalidCursor
		}
		*order = ` ORDER BY uc.completed_at DESC NULLS LAST, uc.id DESC`
		if nullable {
			*args = append(*args, cid)
			a := *argn
			*argn++
			return fmt.Sprintf(` AND uc.completed_at IS NULL AND uc.id < $%d`, a), nil
		}
		*args = append(*args, ts, cid)
		a, b := *argn, *argn+1
		*argn += 2
		return fmt.Sprintf(` AND (uc.completed_at < $%d OR (uc.completed_at = $%d AND uc.id < $%d) OR uc.completed_at IS NULL)`, a, a, b), nil
	}
}

func encodeCardsCursor(sort string, favorites bool, rating float64, cardID int, completed, favoriteMarked *time.Time) (string, error) {
	if favorites && sort != "rating_desc" && sort != "rating_asc" {
		if favoriteMarked == nil {
			return "", ErrInvalidCursor
		}
		return encodeFavCursor(*favoriteMarked, cardID), nil
	}
	switch sort {
	case "rating_desc":
		return encodeRatingCursor(rating, cardID, true), nil
	case "rating_asc":
		return encodeRatingCursor(rating, cardID, false), nil
	default:
		return encodeRecentCursor(completed, cardID), nil
	}
}

func encodeFavCursor(t time.Time, cardID int) string {
	us := t.UTC().UnixMicro()
	return fmt.Sprintf("fav1.%d.%d", us, cardID)
}

func decodeFavCursor(cur string) (time.Time, int, bool) {
	parts := strings.Split(cur, ".")
	if len(parts) != 3 || parts[0] != "fav1" {
		return time.Time{}, 0, false
	}
	us, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	if err != nil {
		return time.Time{}, 0, false
	}
	cid, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil {
		return time.Time{}, 0, false
	}
	return time.UnixMicro(us).UTC(), cid, true
}

func encodeRecentCursor(completed *time.Time, cardID int) string {
	if completed == nil {
		return fmt.Sprintf("rec0.%d", cardID)
	}
	us := completed.UTC().UnixMicro()
	return fmt.Sprintf("rec1.%d.%d", us, cardID)
}

func decodeRecentCursor(cur string) (time.Time, int, bool, bool) {
	parts := strings.Split(cur, ".")
	if len(parts) == 2 && parts[0] == "rec0" {
		cid, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return time.Time{}, 0, false, false
		}
		return time.Time{}, cid, true, true
	}
	if len(parts) != 3 || parts[0] != "rec1" {
		return time.Time{}, 0, false, false
	}
	us, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	if err != nil {
		return time.Time{}, 0, false, false
	}
	cid, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil {
		return time.Time{}, 0, false, false
	}
	return time.UnixMicro(us).UTC(), cid, false, true
}

func encodeRatingCursor(rating float64, cardID int, desc bool) string {
	prefix := "rta"
	if desc {
		prefix = "rtd"
	}
	return fmt.Sprintf("%s,%.6f,%d", prefix, rating, cardID)
}

func decodeRatingCursor(cur string, desc bool) (float64, int, bool) {
	prefix := "rtd"
	if !desc {
		prefix = "rta"
	}
	parts := strings.Split(cur, ",")
	if len(parts) != 3 || parts[0] != prefix {
		return 0, 0, false
	}
	var r float64
	var cid int
	if _, err := fmt.Sscanf(parts[1]+" "+parts[2], "%f %d", &r, &cid); err != nil {
		return 0, 0, false
	}
	return r, cid, true
}

func loadCategoryNames(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]string, error) {
	if len(ids) == 0 {
		return map[int]string{}, nil
	}
	ids32, err := pgconv.Int32s(ids)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListUserCardCategoryNamesByIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}
	out := map[int]string{}
	for _, row := range rows {
		out[int(row.ID)] = row.Name
	}
	return out, nil
}

func loadTagsForCards(ctx context.Context, pool *pgxpool.Pool, cardIDs []int) (map[int][]string, error) {
	if len(cardIDs) == 0 {
		return map[int][]string{}, nil
	}
	cardIDs32, err := pgconv.Int32s(cardIDs)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListCardTagsByCardIDs(ctx, cardIDs32)
	if err != nil {
		return nil, err
	}
	out := map[int][]string{}
	for _, row := range rows {
		cid := int(row.CardID)
		out[cid] = append(out[cid], row.Tag)
	}
	return out, nil
}

func mapCardRow(r cardRow, catNames map[int]string, tags []string) UserCardItem {
	title := "Untitled"
	if r.filmTitle != nil && *r.filmTitle != "" {
		title = *r.filmTitle
	}
	display := title
	if r.displayTitle != nil && strings.TrimSpace(*r.displayTitle) != "" {
		display = strings.TrimSpace(*r.displayTitle)
	}
	catName := catNames[r.catID]
	if catName == "" {
		catName = defaultCategoryName
	}
	if tags == nil {
		tags = []string{}
	}
	genres := r.genres
	if genres == nil {
		genres = []string{}
	}
	var releaseYear *int
	var releaseDate *string
	if r.filmYear != nil {
		releaseYear = r.filmYear
	} else if r.gameReleased != nil && len(*r.gameReleased) >= 4 {
		if y, err := strconv.Atoi((*r.gameReleased)[:4]); err == nil && y > 0 {
			releaseYear = &y
		}
		d := *r.gameReleased
		releaseDate = &d
	}
	watch := r.watch
	ext := r.externalID
	return UserCardItem{
		ID: r.id, FilmID: r.filmID, FilmKinopoiskID: r.kpID, FilmGenres: genres,
		FilmPrimaryDirectorKinopoiskID: r.dirKp, FilmPrimaryDirectorName: r.dirName,
		FilmTitle: title, FilmYear: r.filmYear, ReleaseYear: releaseYear, ReleaseDate: releaseDate,
		FilmPosterURL: r.poster, CatalogItemID: r.catItem, Provider: r.provider, ExternalID: ext,
		DisplayTitle: display, DisplayCoverURL: catalog.EffectiveCardCoverURL(r.cover, r.poster, r.gameBackground), Rating: r.rating, Company: r.company,
		MoodBefore: r.moodB, MoodAfter: r.moodA, CustomTags: tags, WatchNote: watch,
		Category: CardCategorySnippet{ID: r.catID, Name: catName}, IsFavorite: r.isFavorite, AudioURL: r.audio,
	}
}

func cardIDsFromRows(raw []cardRow) []int {
	ids := make([]int, len(raw))
	for i, r := range raw {
		ids[i] = r.id
	}
	return ids
}

func catIDsFromRows(raw []cardRow) []int {
	ids := make([]int, 0, len(raw))
	seen := map[int]struct{}{}
	for _, r := range raw {
		if _, ok := seen[r.catID]; ok {
			continue
		}
		seen[r.catID] = struct{}{}
		ids = append(ids, r.catID)
	}
	return ids
}

func filmIDsFromCardItems(items []UserCardItem) []int {
	out := make([]int, 0, len(items))
	seen := map[int]struct{}{}
	for _, it := range items {
		if it.FilmID == nil {
			continue
		}
		fid := *it.FilmID
		if _, ok := seen[fid]; ok {
			continue
		}
		seen[fid] = struct{}{}
		out = append(out, fid)
	}
	return out
}

// attachCardItemPalettes loads cached poster palettes and triggers background extraction when missing.
// Errors are ignored so card listing never fails because of palette work.
func attachCardItemPalettes(ctx context.Context, pool *pgxpool.Pool, items []UserCardItem) {
	if len(items) == 0 || pool == nil {
		return
	}
	filmIDs := filmIDsFromCardItems(items)
	palettes, err := filmpalette.LoadByFilmIDs(ctx, db.New(pool), filmIDs)
	if err != nil {
		return
	}
	for i := range items {
		if items[i].FilmID == nil {
			continue
		}
		fid := *items[i].FilmID
		var stored *filmpalette.Stored
		if pal, ok := palettes[fid]; ok {
			stored = &pal
			items[i].PaletteDominant = pal.Dominant
			items[i].PaletteAccent = pal.Accent
			items[i].PaletteMuted = pal.Muted
		}
		maybeEnsureCardItemPalette(pool, fid, items[i].FilmPosterURL, stored)
	}
}

func maybeEnsureCardItemPalette(pool *pgxpool.Pool, filmID int, poster *string, stored *filmpalette.Stored) {
	if stored != nil && stored.Dominant != nil {
		return
	}
	if poster == nil {
		return
	}
	p := strings.TrimSpace(*poster)
	if p == "" {
		return
	}
	filmpalette.EnsureAsync(pool, filmID, p)
}
