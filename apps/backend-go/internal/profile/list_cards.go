package profile

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/filmony/filmony/backend-go/internal/genres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListCardsParams mirrors public profile cards query params.
type ListCardsParams struct {
	UserID              uuid.UUID
	ViewerID            uuid.UUID
	Cursor              string
	Limit               int
	FavoritesOnly       bool
	Sort                string
	TagsAll             []string
	YearMin             *int
	YearMax             *int
	Company             *string
	MoodBefore          *string
	MoodAfter           *string
	FilmTitle           *string
	CategoryID          *int
	CompletedOn         *time.Time
	DirectorKinopoiskID *int
	ActorKinopoiskID    *int
	FranchiseKey        *string
	GenreSlug           *string
	RatingMin           *float64
	RatingMax           *float64
	YearRecapsOnly      bool
}

const defaultCategoryName = "Основная"

// ListUserCards returns paginated cards for a public profile.
func ListUserCards(ctx context.Context, pool *pgxpool.Pool, p ListCardsParams) (UserCardPage, error) {
	if p.Limit < 1 {
		p.Limit = 20
	}
	if p.Limit > 50 {
		p.Limit = 50
	}
	if p.Sort == "" {
		p.Sort = "recent"
	}
	if p.YearRecapsOnly {
		recaps, err := loadYearRecapLibraryItems(ctx, pool, p.UserID, p.ViewerID, time.Now().UTC())
		if err != nil {
			return UserCardPage{}, err
		}
		items := make([]UserCardItem, 0, len(recaps))
		for _, r := range recaps {
			items = append(items, r.item)
		}
		if len(items) > p.Limit {
			items = items[:p.Limit]
		}
		attachCardItemPalettes(ctx, pool, items)
		return UserCardPage{Items: items}, nil
	}
	if p.CategoryID != nil {
		ok, err := categoryOwned(ctx, pool, p.UserID, *p.CategoryID)
		if err != nil {
			return UserCardPage{}, err
		}
		if !ok {
			return UserCardPage{}, ErrInvalidCategoryFilter
		}
	}
	var genreLabel *string
	if p.GenreSlug != nil && *p.GenreSlug != "" {
		label, err := genres.ResolveBySlug(ctx, pool, *p.GenreSlug)
		if err != nil {
			return UserCardPage{}, err
		}
		if label == "" {
			return UserCardPage{}, ErrInvalidGenreFilter
		}
		genreLabel = &label
	}

	page, err := queryUserCards(ctx, pool, p, genreLabel)
	if err != nil {
		return UserCardPage{}, err
	}
	attachCardItemPalettes(ctx, pool, page.Items)
	if err := attachCommunityFields(ctx, pool, page.Items, p.ViewerID, p.UserID); err != nil {
		return UserCardPage{}, err
	}
	return page, nil
}

func queryUserCards(ctx context.Context, pool *pgxpool.Pool, p ListCardsParams, genreLabel *string) (UserCardPage, error) {
	base := `
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE`
	args := []any{p.UserID}
	argn := 2

	if p.FavoritesOnly {
		base += ` AND uc.is_favorite IS TRUE AND uc.favorite_marked_at IS NOT NULL`
	}
	for _, tag := range p.TagsAll {
		base += fmt.Sprintf(` AND EXISTS (SELECT 1 FROM card_tag t WHERE t.card_id = uc.id AND t.tag = $%d)`, argn)
		args = append(args, tag)
		argn++
	}
	if p.YearMin != nil || p.YearMax != nil {
		base += ` AND f.year IS NOT NULL`
		if p.YearMin != nil {
			base += fmt.Sprintf(` AND f.year >= $%d`, argn)
			args = append(args, *p.YearMin)
			argn++
		}
		if p.YearMax != nil {
			base += fmt.Sprintf(` AND f.year <= $%d`, argn)
			args = append(args, *p.YearMax)
			argn++
		}
	}
	if p.Company != nil {
		base += fmt.Sprintf(` AND uc.company = $%d`, argn)
		args = append(args, *p.Company)
		argn++
	}
	if p.MoodBefore != nil {
		base += fmt.Sprintf(` AND uc.mood_before = $%d`, argn)
		args = append(args, *p.MoodBefore)
		argn++
	}
	if p.MoodAfter != nil {
		base += fmt.Sprintf(` AND uc.mood_after = $%d`, argn)
		args = append(args, *p.MoodAfter)
		argn++
	}
	if p.FilmTitle != nil {
		pat := "%" + escapeILIKE(*p.FilmTitle) + "%"
		base += fmt.Sprintf(` AND (f.title ILIKE $%d ESCAPE '\' OR uc.display_title ILIKE $%d ESCAPE '\')`, argn, argn)
		args = append(args, pat)
		argn++
	}
	if p.CategoryID != nil {
		base += fmt.Sprintf(` AND uc.user_card_category_id = $%d`, argn)
		args = append(args, *p.CategoryID)
		argn++
	}
	if p.CompletedOn != nil {
		base += fmt.Sprintf(` AND (COALESCE(uc.completed_at, uc.created_at) AT TIME ZONE 'UTC')::date = $%d::date`, argn)
		args = append(args, p.CompletedOn.Format("2006-01-02"))
		argn++
	}
	if p.DirectorKinopoiskID != nil {
		base += fmt.Sprintf(` AND f.primary_director_kinopoisk_id = $%d`, argn)
		args = append(args, *p.DirectorKinopoiskID)
		argn++
	}
	if p.ActorKinopoiskID != nil {
		base += fmt.Sprintf(` AND EXISTS (
  SELECT 1 FROM film_actor fa JOIN person pe ON pe.id = fa.person_id
  WHERE fa.film_id = f.id AND pe.kinopoisk_id = $%d)`, argn)
		args = append(args, *p.ActorKinopoiskID)
		argn++
	}
	if p.FranchiseKey != nil {
		base += fmt.Sprintf(` AND f.franchise_key = $%d`, argn)
		args = append(args, *p.FranchiseKey)
		argn++
	}
	if genreLabel != nil {
		base += fmt.Sprintf(` AND $%d = ANY(f.genres)`, argn)
		args = append(args, *genreLabel)
		argn++
	}
	if p.RatingMin != nil {
		base += fmt.Sprintf(` AND uc.rating >= $%d`, argn)
		args = append(args, *p.RatingMin)
		argn++
	}
	if p.RatingMax != nil {
		base += fmt.Sprintf(` AND uc.rating < $%d`, argn)
		args = append(args, *p.RatingMax)
		argn++
	}

	order := ` ORDER BY uc.completed_at DESC NULLS LAST, uc.id DESC`
	cursorSQL, err := applyCardsCursor(p, &args, &argn, &order)
	if err != nil {
		return UserCardPage{}, err
	}
	base += cursorSQL + order

	limit := p.Limit + 1
	base += fmt.Sprintf(` LIMIT $%d`, argn)
	args = append(args, limit)

	q := `
SELECT uc.id, uc.provider, uc.external_id, uc.film_id, f.kinopoisk_id, f.genres,
       f.primary_director_kinopoisk_id, f.primary_director_name, f.title, f.year, f.poster_url,
       uc.catalog_item_id, uc.display_title, uc.display_cover_url, uc.rating, uc.company,
       uc.mood_before, uc.mood_after, uc.watch_note, uc.is_favorite, uc.user_card_category_id,
       uc.audio_url, uc.completed_at, uc.favorite_marked_at, g.released, g.background_image` + base

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return UserCardPage{}, err
	}
	defer rows.Close()

	var raw []cardRow
	for rows.Next() {
		var r cardRow
		if err := rows.Scan(
			&r.id, &r.provider, &r.externalID, &r.filmID, &r.kpID, &r.genres,
			&r.dirKp, &r.dirName, &r.filmTitle, &r.filmYear, &r.poster,
			&r.catItem, &r.displayTitle, &r.cover, &r.rating, &r.company,
			&r.moodB, &r.moodA, &r.watch, &r.isFavorite, &r.catID, &r.audio, &r.completed, &r.favoriteMarked, &r.gameReleased, &r.gameBackground,
		); err != nil {
			return UserCardPage{}, err
		}
		raw = append(raw, r)
	}
	if err := rows.Err(); err != nil {
		return UserCardPage{}, err
	}

	hasMore := len(raw) > p.Limit
	if hasMore {
		raw = raw[:p.Limit]
	}
	catNames, err := loadCategoryNames(ctx, pool, catIDsFromRows(raw))
	if err != nil {
		return UserCardPage{}, err
	}
	tagsByCard, err := loadTagsForCards(ctx, pool, cardIDsFromRows(raw))
	if err != nil {
		return UserCardPage{}, err
	}

	items := make([]UserCardItem, 0, len(raw))
	sortable := make([]sortableCard, 0, len(raw))
	for _, r := range raw {
		item := mapCardRow(r, catNames, tagsByCard[r.id])
		items = append(items, item)
		sortAt := time.Time{}
		if r.completed != nil {
			sortAt = *r.completed
		}
		sortable = append(sortable, sortableCard{item: item, sortAt: sortAt})
	}

	if p.Cursor == "" && p.Sort == "recent" && filtersAllowYearRecapMerge(p, genreLabel) {
		recaps, err := loadYearRecapLibraryItems(ctx, pool, p.UserID, p.ViewerID, time.Now().UTC())
		if err != nil {
			return UserCardPage{}, err
		}
		if len(recaps) > 0 {
			poolLimit := p.Limit
			if hasMore {
				poolLimit++
			}
			merged := mergeYearRecapsIntoRecentPage(recaps, sortable, poolLimit)
			if len(merged) > p.Limit {
				hasMore = true
				items = merged[:p.Limit]
			} else {
				items = merged
			}
		}
	}

	var next *string
	if hasMore && len(raw) > 0 {
		last := raw[len(raw)-1]
		cur, err := encodeCardsCursor(p.Sort, p.FavoritesOnly, last.rating, last.id, last.completed, last.favoriteMarked)
		if err != nil {
			return UserCardPage{}, err
		}
		next = &cur
	}
	return UserCardPage{Items: items, NextCursor: next}, nil
}

func escapeILIKE(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
