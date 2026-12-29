package cards

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/filmpalette"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

type loadedRow struct {
	id, catID                                                                        int
	userID                                                                           uuid.UUID
	provider, company, moodB, moodA, watch                                           string
	externalID, displayTitle, sourceURL, audio                                       *string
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

func loadRowsByIDs(ctx context.Context, queries *db.Queries, ids []int) ([]loadedRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	ids32, err := pgconv.Int32s(ids)
	if err != nil {
		return nil, err
	}
	sqlRows, err := queries.ListUserCardsForHydrateByIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}
	byID := map[int]loadedRow{}
	for _, row := range sqlRows {
		r := hydrateRowFromSQLC(row)
		byID[r.id] = r
	}
	order := make([]loadedRow, 0, len(ids))
	for _, id := range ids {
		if r, ok := byID[id]; ok {
			order = append(order, r)
		}
	}
	return order, nil
}

func loadCategoryNames(ctx context.Context, queries *db.Queries, ids []int) (map[int]string, error) {
	if len(ids) == 0 {
		return map[int]string{}, nil
	}
	ids32, err := pgconv.Int32s(ids)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListUserCardCategoryNamesByIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}
	out := map[int]string{}
	for _, row := range rows {
		out[int(row.ID)] = row.Name
	}
	return out, nil
}

func loadTagsForCards(ctx context.Context, queries *db.Queries, cardIDs []int) (map[int][]string, error) {
	if len(cardIDs) == 0 {
		return map[int][]string{}, nil
	}
	cardIDs32, err := pgconv.Int32s(cardIDs)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListCardTagsByCardIDs(ctx, cardIDs32)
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

func filmIDsFromRows(rows []loadedRow) []int {
	seen := map[int]struct{}{}
	out := make([]int, 0, len(rows))
	for _, r := range rows {
		if r.filmID == nil {
			continue
		}
		if _, ok := seen[*r.filmID]; ok {
			continue
		}
		seen[*r.filmID] = struct{}{}
		out = append(out, *r.filmID)
	}
	return out
}

func loadPalettesBestEffort(ctx context.Context, queries *db.Queries, rows []loadedRow) map[int]filmpalette.Stored {
	palettes, err := filmpalette.LoadByFilmIDs(ctx, queries, filmIDsFromRows(rows))
	if err != nil {
		return map[int]filmpalette.Stored{}
	}
	return palettes
}

func maybeEnsureFilmPalette(pool *pgxpool.Pool, filmID int, poster *string, stored *filmpalette.Stored) {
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

func applyPalettesToDetails(pool *pgxpool.Pool, rows []loadedRow, details []Detail, palettes map[int]filmpalette.Stored) {
	for i, r := range rows {
		if r.filmID == nil {
			continue
		}
		fid := *r.filmID
		var stored *filmpalette.Stored
		if pal, ok := palettes[fid]; ok {
			stored = &pal
			details[i].PaletteDominant = pal.Dominant
			details[i].PaletteAccent = pal.Accent
			details[i].PaletteMuted = pal.Muted
		}
		maybeEnsureFilmPalette(pool, fid, r.poster, stored)
	}
}

// EnrichFeedCardPalettes attaches palette fields to feed items (same order as rows).
func EnrichFeedCardPalettes(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries, rows []loadedRow, items []FeedPageItem) {
	if len(rows) != len(items) {
		return
	}
	palettes := loadPalettesBestEffort(ctx, queries, rows)
	for i, r := range rows {
		if r.filmID == nil {
			continue
		}
		fid := *r.filmID
		var stored *filmpalette.Stored
		if pal, ok := palettes[fid]; ok {
			stored = &pal
			for k, v := range filmpalette.AttachMap(pal.Dominant, pal.Accent, pal.Muted) {
				items[i][k] = v
			}
		} else {
			for k, v := range filmpalette.AttachMap(nil, nil, nil) {
				items[i][k] = v
			}
		}
		maybeEnsureFilmPalette(pool, fid, r.poster, stored)
	}
}

func communityForRow(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries, r loadedRow) (catalog.CommunityStats, error) {
	if r.catItem != nil {
		catItem32, err := safeint.Int32FromInt(*r.catItem)
		if err != nil {
			return catalog.CommunityStats{}, err
		}
		links, err := queries.GetCatalogItemLinks(ctx, catItem32)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return catalog.CommunityStats{}, err
		}
		if err == nil {
			if filmID := pgconv.Int4Ptr(links.FilmID); filmID != nil {
				return catalog.StatsForFilmID(ctx, pool, *filmID)
			}
		}
		return catalog.CommunityStats{}, nil
	}
	if r.filmID != nil {
		return catalog.StatsForFilmID(ctx, pool, *r.filmID)
	}
	return catalog.CommunityStats{}, nil
}

func hydrateDetails(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries, ids []int, viewerID uuid.UUID) ([]Detail, error) {
	rows, err := loadRowsByIDs(ctx, queries, ids)
	if err != nil {
		return nil, err
	}
	catIDs := make([]int, 0, len(rows))
	cardIDs := make([]int, 0, len(rows))
	for _, r := range rows {
		catIDs = append(catIDs, r.catID)
		cardIDs = append(cardIDs, r.id)
	}
	catNames, err := loadCategoryNames(ctx, queries, catIDs)
	if err != nil {
		return nil, err
	}
	tagsByCard, err := loadTagsForCards(ctx, queries, cardIDs)
	if err != nil {
		return nil, err
	}
	plannedCtx, err := loadPlannedContexts(ctx, pool, queries, rows)
	if err != nil {
		return nil, err
	}
	filmIDInts := make([]int, 0)
	seenFilm := map[int]struct{}{}
	for _, r := range rows {
		if r.filmID != nil {
			if _, ok := seenFilm[*r.filmID]; !ok {
				seenFilm[*r.filmID] = struct{}{}
				filmIDInts = append(filmIDInts, *r.filmID)
			}
		}
	}
	filmIDs, err := safeint.Int32s(filmIDInts)
	if err != nil {
		return nil, err
	}
	badgesByFilm, err := loadAwardBadgesByFilmIDs(ctx, queries, filmIDs)
	if err != nil {
		return nil, err
	}
	sums, err := reactions.Load(ctx, pool, viewerID, "movie_card", cardIDs)
	if err != nil {
		return nil, err
	}
	out := make([]Detail, 0, len(rows))
	for _, r := range rows {
		st, err := communityForRow(ctx, pool, queries, r)
		if err != nil {
			return nil, err
		}
		detail := rowToDetail(r, catNames[r.catID], tagsByCard[r.id], viewerID, r.userID, st)
		if s, ok := sums[r.id]; ok {
			detail.Reactions = reactionSummaryFrom(s)
		}
		if r.filmID != nil {
			if badges, ok := badgesByFilm[*r.filmID]; ok {
				detail.AwardBadges = badges
			} else {
				detail.AwardBadges = []any{}
			}
		}
		if pc, ok := plannedCtx[r.id]; ok {
			detail.WatchlistEntryID = pc.entryID
			detail.PlannedWatchPartners = pc.partners
		}
		out = append(out, detail)
	}
	palettes := loadPalettesBestEffort(ctx, queries, rows)
	applyPalettesToDetails(pool, rows, out, palettes)
	return out, nil
}

func reactionSummaryFrom(s reactions.Summary) ReactionSummary {
	counts := make([]any, len(s.Counts))
	for i := range s.Counts {
		counts[i] = s.Counts[i]
	}
	return ReactionSummary{Counts: counts, MyReactionTypeIDs: s.MyReactionTypeIDs}
}
