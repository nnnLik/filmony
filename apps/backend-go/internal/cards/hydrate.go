package cards

import (
	"context"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

type loadedRow struct {
	id, catID                                                                        int
	userID                                                                           uuid.UUID
	provider, company, moodB, moodA, watch                                           string
	externalID, displayTitle, audio                                                  *string
	filmID, kpID, dirKp, catItem                                                     *int
	genres                                                                           []string
	dirName, filmTitle, poster, cover, gameReleased, gameBackground, gameDescription *string
	filmYear                                                                         *int
	rating                                                                           float64
	isFavorite, isPlanned                                                            bool
	displaySummary                                                                   *string
	filmShort, filmLong                                                              *string
	slug                                                                             string
	username, firstName, lastName, photoURL, displayName                             *string
}

const defaultCategory = "Основная"

func loadRowsByIDs(ctx context.Context, pool *pgxpool.Pool, ids []int) ([]loadedRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := `
SELECT uc.id, uc.user_id, uc.provider, uc.company, uc.mood_before, uc.mood_after, uc.watch_note,
       uc.external_id, uc.display_title, uc.display_cover_url, uc.display_summary, uc.audio_url,
       uc.film_id, f.kinopoisk_id, f.genres, f.primary_director_kinopoisk_id, f.primary_director_name,
       f.title, f.year, f.poster_url, f.short_description, f.description,
       uc.catalog_item_id, g.released, g.background_image, g.description, uc.rating, uc.is_favorite, uc.is_planned, uc.user_card_category_id,
       u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE uc.id = ANY($1)`
	rows, err := pool.Query(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[int]loadedRow{}
	order := make([]loadedRow, 0, len(ids))
	for rows.Next() {
		var r loadedRow
		if err := rows.Scan(
			&r.id, &r.userID, &r.provider, &r.company, &r.moodB, &r.moodA, &r.watch,
			&r.externalID, &r.displayTitle, &r.cover, &r.displaySummary, &r.audio,
			&r.filmID, &r.kpID, &r.genres, &r.dirKp, &r.dirName,
			&r.filmTitle, &r.filmYear, &r.poster, &r.filmShort, &r.filmLong,
			&r.catItem, &r.gameReleased, &r.gameBackground, &r.gameDescription, &r.rating, &r.isFavorite, &r.isPlanned, &r.catID,
			&r.slug, &r.username, &r.firstName, &r.lastName, &r.photoURL, &r.displayName,
		); err != nil {
			return nil, err
		}
		byID[r.id] = r
	}
	for _, id := range ids {
		if r, ok := byID[id]; ok {
			order = append(order, r)
		}
	}
	return order, rows.Err()
}

func loadCategoryNames(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]string, error) {
	if len(ids) == 0 {
		return map[int]string{}, nil
	}
	rows, err := pool.Query(ctx, `SELECT id, name FROM user_card_category WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]string{}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func loadTagsForCards(ctx context.Context, pool *pgxpool.Pool, cardIDs []int) (map[int][]string, error) {
	if len(cardIDs) == 0 {
		return map[int][]string{}, nil
	}
	rows, err := pool.Query(ctx, `SELECT card_id, tag FROM card_tag WHERE card_id = ANY($1) ORDER BY tag`, cardIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]string{}
	for rows.Next() {
		var cid int
		var tag string
		if err := rows.Scan(&cid, &tag); err != nil {
			return nil, err
		}
		out[cid] = append(out[cid], tag)
	}
	return out, rows.Err()
}

func rowToDetail(r loadedRow, catName string, tags []string, viewerID, ownerID uuid.UUID, community catalog.CommunityStats) Detail {
	title := "Untitled"
	if r.filmTitle != nil && *r.filmTitle != "" {
		title = *r.filmTitle
	}
	display := title
	if r.displayTitle != nil && strings.TrimSpace(*r.displayTitle) != "" {
		display = strings.TrimSpace(*r.displayTitle)
	}
	if catName == "" {
		catName = defaultCategory
	}
	if tags == nil {
		tags = []string{}
	}
	filmShort := r.filmShort
	filmLong := r.filmLong
	if (filmShort == nil || strings.TrimSpace(*filmShort) == "") &&
		(filmLong == nil || strings.TrimSpace(*filmLong) == "") &&
		r.gameDescription != nil && strings.TrimSpace(*r.gameDescription) != "" {
		filmShort = catalog.GameShortDescription(r.gameDescription)
		filmLong = r.gameDescription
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
	contrarian := false
	if viewerID == ownerID && community.AvgRating != nil && community.RatingsCount >= 3 {
		if diff := r.rating - *community.AvgRating; diff >= 4 || diff <= -4 {
			contrarian = true
		}
	}
	author := CommentAuthor{
		ID: r.userID, ProfileSlug: r.slug,
		Username: r.username, FirstName: r.firstName, LastName: r.lastName,
		PhotoURL: r.photoURL, DisplayName: r.displayName,
	}
	return Detail{
		ID: r.id, UserID: r.userID, CardAuthor: author,
		FilmID: r.filmID, FilmKinopoiskID: r.kpID, FilmGenres: genres,
		FilmPrimaryDirectorKinopoiskID: r.dirKp, FilmPrimaryDirectorName: r.dirName,
		FilmTitle: title, FilmYear: r.filmYear, ReleaseYear: releaseYear, ReleaseDate: releaseDate,
		FilmPosterURL: r.poster, CatalogItemID: r.catItem, Provider: r.provider, ExternalID: r.externalID,
		DisplayTitle: display, DisplayCoverURL: catalog.EffectiveCardCoverURL(r.cover, r.poster, r.gameBackground), DisplaySummary: r.displaySummary,
		Rating: r.rating, Company: r.company, MoodBefore: r.moodB, MoodAfter: r.moodA,
		CustomTags: tags, WatchNote: r.watch,
		Category:   CategorySnippet{ID: r.catID, Name: catName},
		IsFavorite: r.isFavorite, IsPlanned: r.isPlanned, Reactions: emptyReactions(), AudioURL: r.audio,
		CommunityAvgRating: community.AvgRating, IsContrarian: contrarian,
		AwardBadges: []any{}, FilmShortDescription: filmShort, FilmDescription: filmLong,
		PlannedWatchPartners: []PlannedPartner{}, WatchlistEntryID: nil,
	}
}

func rowToFeedCard(r loadedRow, catName string, tags []string, feedSource string, commentsCount int) FeedPageItem {
	d := rowToDetail(r, catName, tags, uuid.Nil, r.userID, catalog.CommunityStats{})
	item := FeedPageItem{
		"kind":                               "movie_card",
		"id":                                 d.ID,
		"user_id":                            d.UserID,
		"card_author":                        d.CardAuthor,
		"film_id":                            d.FilmID,
		"film_kinopoisk_id":                  d.FilmKinopoiskID,
		"film_genres":                        d.FilmGenres,
		"film_primary_director_kinopoisk_id": d.FilmPrimaryDirectorKinopoiskID,
		"film_primary_director_name":         d.FilmPrimaryDirectorName,
		"film_title":                         d.FilmTitle,
		"film_year":                          d.FilmYear,
		"release_year":                       d.ReleaseYear,
		"release_date":                       d.ReleaseDate,
		"film_poster_url":                    d.FilmPosterURL,
		"catalog_item_id":                    d.CatalogItemID,
		"provider":                           d.Provider,
		"external_id":                        d.ExternalID,
		"display_title":                      d.DisplayTitle,
		"display_cover_url":                  d.DisplayCoverURL,
		"display_summary":                    d.DisplaySummary,
		"rating":                             d.Rating,
		"company":                            d.Company,
		"mood_before":                        d.MoodBefore,
		"mood_after":                         d.MoodAfter,
		"custom_tags":                        d.CustomTags,
		"watch_note":                         d.WatchNote,
		"category":                           d.Category,
		"is_favorite":                        d.IsFavorite,
		"is_planned":                         d.IsPlanned,
		"reactions":                          emptyReactions(),
		"audio_url":                          d.AudioURL,
		"feed_source":                        feedSource,
		"comments_count":                     commentsCount,
		"comments_preview":                   []any{},
	}
	return item
}

func communityForRow(ctx context.Context, pool *pgxpool.Pool, r loadedRow) (catalog.CommunityStats, error) {
	if r.catItem != nil {
		var filmID *int
		err := pool.QueryRow(ctx, `SELECT film_id FROM catalog_item WHERE id = $1`, *r.catItem).Scan(&filmID)
		if err != nil && err != pgx.ErrNoRows {
			return catalog.CommunityStats{}, err
		}
		if filmID != nil {
			return catalog.StatsForFilmID(ctx, pool, *filmID)
		}
		return catalog.CommunityStats{}, nil
	}
	if r.filmID != nil {
		return catalog.StatsForFilmID(ctx, pool, *r.filmID)
	}
	return catalog.CommunityStats{}, nil
}

func hydrateDetails(ctx context.Context, pool *pgxpool.Pool, ids []int, viewerID uuid.UUID) ([]Detail, error) {
	rows, err := loadRowsByIDs(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	catIDs := make([]int, 0, len(rows))
	cardIDs := make([]int, 0, len(rows))
	for _, r := range rows {
		catIDs = append(catIDs, r.catID)
		cardIDs = append(cardIDs, r.id)
	}
	catNames, err := loadCategoryNames(ctx, pool, catIDs)
	if err != nil {
		return nil, err
	}
	tagsByCard, err := loadTagsForCards(ctx, pool, cardIDs)
	if err != nil {
		return nil, err
	}
	sums, err := reactions.Load(ctx, pool, viewerID, "movie_card", cardIDs)
	if err != nil {
		return nil, err
	}
	out := make([]Detail, 0, len(rows))
	for _, r := range rows {
		st, err := communityForRow(ctx, pool, r)
		if err != nil {
			return nil, err
		}
		detail := rowToDetail(r, catNames[r.catID], tagsByCard[r.id], viewerID, r.userID, st)
		if s, ok := sums[r.id]; ok {
			detail.Reactions = reactionSummaryFrom(s)
		}
		out = append(out, detail)
	}
	return out, nil
}

func reactionSummaryFrom(s reactions.Summary) ReactionSummary {
	counts := make([]any, len(s.Counts))
	for i := range s.Counts {
		counts[i] = s.Counts[i]
	}
	return ReactionSummary{Counts: counts, MyReactionTypeIDs: s.MyReactionTypeIDs}
}
