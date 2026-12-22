package watchlist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

var (
	ErrCardReferenceRequired = errors.New("card reference required")
	ErrFilmNotFound          = errors.New("film not found")
	ErrCatalogItemNotFound   = errors.New("catalog item not found")
	ErrDuplicateEntry        = errors.New("watchlist entry already exists")
	ErrMovieCardExists       = errors.New("movie card already exists")
	ErrCategoryNotOwned      = errors.New("category not owned")
)

// CreateEntryInput is the domain payload for adding a watchlist row + planned card.
type CreateEntryInput struct {
	UserID           uuid.UUID
	FilmID           *int
	CatalogItemID    *int
	CardID           string
	ProviderMeta     json.RawMessage
	WatchTag         string
	Company          string
	CategoryID       *int
	WatchNote        string
	WatchWithUserIDs []uuid.UUID
}

// CreateEntryResult holds the new watchlist entry id.
type CreateEntryResult struct {
	EntryID int
}

type resolvedTarget struct {
	cardID          string
	providerMeta    []byte
	provider        string
	externalID      *string
	filmID          *int
	catalogItemID   *int
	displayTitle    *string
	displayCoverURL *string
	sourceURL       *string
}

// CreateEntry creates a planned user_card and watchlist_entry for the user.
func CreateEntry(ctx context.Context, pool *pgxpool.Pool, in CreateEntryInput) (CreateEntryResult, error) {
	target, err := resolveCreateTarget(ctx, pool, in)
	if err != nil {
		return CreateEntryResult{}, err
	}
	if strings.TrimSpace(in.WatchTag) == "" {
		in.WatchTag = "watch_later"
	}
	company := strings.TrimSpace(in.Company)
	if company == "" {
		company = "alone"
	}
	if err := assertNoRatedCard(ctx, pool, in.UserID, target); err != nil {
		return CreateEntryResult{}, err
	}
	catID, err := resolveCategoryID(ctx, pool, in.UserID, in.CategoryID)
	if err != nil {
		return CreateEntryResult{}, err
	}
	watchWith := in.WatchWithUserIDs
	if watchWith == nil {
		watchWith = []uuid.UUID{}
	}
	watchWithJSON, err := json.Marshal(watchWith)
	if err != nil {
		return CreateEntryResult{}, err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return CreateEntryResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	plannedID, err := upsertPlannedCard(ctx, tx, in.UserID, target, company, catID, in.WatchNote)
	if err != nil {
		return CreateEntryResult{}, err
	}
	_ = plannedID // linked via matching keys; hydrate resolves planned_user_card_id

	entryID32, err := db.New(pool).WithTx(tx).InsertWatchlistEntry(ctx, db.InsertWatchlistEntryParams{
		UserID:   pgconv.UUID(in.UserID),
		CardID:   target.cardID,
		Column3:  target.providerMeta,
		WatchTag: in.WatchTag,
		Column5:  watchWithJSON,
	})
	entryID := int(entryID32)
	if err != nil {
		if isUniqueViolation(err, "uq_watchlist_entry_user_card") {
			return CreateEntryResult{}, ErrDuplicateEntry
		}
		return CreateEntryResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CreateEntryResult{}, err
	}
	return CreateEntryResult{EntryID: entryID}, nil
}

func resolveCreateTarget(ctx context.Context, pool *pgxpool.Pool, in CreateEntryInput) (resolvedTarget, error) {
	switch {
	case in.FilmID != nil:
		return resolveFilmTarget(ctx, pool, *in.FilmID)
	case in.CatalogItemID != nil:
		return resolveCatalogTarget(ctx, pool, *in.CatalogItemID)
	case strings.TrimSpace(in.CardID) != "":
		return resolveCardIDTarget(ctx, pool, in.CardID, in.ProviderMeta)
	default:
		return resolvedTarget{}, ErrCardReferenceRequired
	}
}

func resolveFilmTarget(ctx context.Context, pool *pgxpool.Pool, filmID int) (resolvedTarget, error) {
	queries := db.New(pool)
	filmID32, err := safeint.Int32FromInt(filmID)
	if err != nil {
		return resolvedTarget{}, err
	}
	row, err := queries.GetFilmKinopoiskIDTitlePosterByID(ctx, filmID32)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resolvedTarget{}, ErrFilmNotFound
		}
		return resolvedTarget{}, err
	}
	kp := int(row.KinopoiskID)
	title := row.Title
	poster := pgconv.TextPtr(row.PosterUrl)
	cardID := CardIDForKinopoisk(kp)
	ext := strconv.Itoa(kp)
	meta, err := json.Marshal(kinopoiskProviderMeta(title, poster))
	if err != nil {
		return resolvedTarget{}, err
	}
	var catalogID *int
	if cid, err := queries.GetCatalogItemIDByFilmID(ctx, pgtype.Int4{Int32: filmID32, Valid: true}); err == nil {
		v := int(cid)
		catalogID = &v
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return resolvedTarget{}, err
	}
	return resolvedTarget{
		cardID:        cardID,
		providerMeta:  meta,
		provider:      "kinopoisk",
		externalID:    &ext,
		filmID:        &filmID,
		catalogItemID: catalogID,
	}, nil
}

func resolveCatalogTarget(ctx context.Context, pool *pgxpool.Pool, catalogItemID int) (resolvedTarget, error) {
	catalogID32, err := safeint.Int32FromInt(catalogItemID)
	if err != nil {
		return resolvedTarget{}, err
	}
	catalogRow, err := db.New(pool).GetCatalogItemProviderExternalFilmByID(ctx, catalogID32)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resolvedTarget{}, ErrCatalogItemNotFound
		}
		return resolvedTarget{}, err
	}
	provider := catalogRow.Provider
	externalID := catalogRow.ExternalID
	filmID := pgconv.Int4Ptr(catalogRow.FilmID)
	catalogID := catalogItemID
	var cardID string
	var meta []byte
	var metaErr error
	switch provider {
	case "kinopoisk":
		kp, convErr := strconv.Atoi(externalID)
		if convErr != nil {
			return resolvedTarget{}, fmt.Errorf("invalid kinopoisk external_id")
		}
		cardID = CardIDForKinopoisk(kp)
		if filmID != nil {
			filmID32, convErr := safeint.Int32FromInt(*filmID)
			if convErr != nil {
				return resolvedTarget{}, convErr
			}
			filmRow, filmErr := db.New(pool).GetFilmTitlePosterByID(ctx, filmID32)
			title, poster := filmRow.Title, pgconv.TextPtr(filmRow.PosterUrl)
			if filmErr != nil {
				title, poster = "", nil
			}
			meta, metaErr = json.Marshal(kinopoiskProviderMeta(title, poster))
		} else {
			meta, metaErr = json.Marshal(map[string]any{
				"provider": "kinopoisk",
				"data":     map[string]any{},
			})
		}
	case "rawg":
		cardID = CardIDForRawg(externalID)
		meta, metaErr = json.Marshal(map[string]any{
			"provider": "rawg",
			"data":     map[string]any{"external_id": externalID},
		})
	default:
		return resolvedTarget{}, fmt.Errorf("unsupported catalog provider %q", provider)
	}
	if metaErr != nil {
		return resolvedTarget{}, metaErr
	}
	ext := externalID
	return resolvedTarget{
		cardID:        cardID,
		providerMeta:  meta,
		provider:      provider,
		externalID:    &ext,
		filmID:        filmID,
		catalogItemID: &catalogID,
	}, nil
}

func resolveCardIDTarget(ctx context.Context, pool *pgxpool.Pool, cardID string, rawMeta json.RawMessage) (resolvedTarget, error) {
	cardID = strings.TrimSpace(cardID)
	if cardID == "" {
		return resolvedTarget{}, ErrCardReferenceRequired
	}
	meta := rawMeta
	if len(meta) == 0 {
		meta = []byte(`{}`)
	}
	var parsed struct {
		Provider string         `json:"provider"`
		Data     map[string]any `json:"data"`
	}
	_ = json.Unmarshal(meta, &parsed)

	out := resolvedTarget{
		cardID:       cardID,
		providerMeta: meta,
	}
	switch {
	case strings.HasPrefix(cardID, "kp:"):
		out.provider = "kinopoisk"
		ext := strings.TrimPrefix(cardID, "kp:")
		out.externalID = &ext
		if kp32, err := safeint.Int32FromAtoi(ext); err == nil {
			queries := db.New(pool)
			if filmRow, filmErr := queries.GetFilmByKinopoiskID(ctx, kp32); filmErr == nil {
				fid := int(filmRow.ID)
				out.filmID = &fid
				if cid, cidErr := queries.GetCatalogItemIDByFilmID(ctx, pgtype.Int4{Int32: filmRow.ID, Valid: true}); cidErr == nil {
					v := int(cid)
					out.catalogItemID = &v
				}
			}
		}
	case strings.HasPrefix(cardID, "rawg:"):
		out.provider = "rawg"
		ext := strings.TrimPrefix(cardID, "rawg:")
		out.externalID = &ext
		if row, rowErr := db.New(pool).GetCatalogItemByRawgExternalID(ctx, ext); rowErr == nil {
			cid := int(row.ID)
			out.catalogItemID = &cid
			out.filmID = pgconv.Int4Ptr(row.FilmID)
		}
	case strings.HasPrefix(cardID, "youtube:"):
		out.provider = "youtube"
		ext := strings.TrimPrefix(cardID, "youtube:")
		out.externalID = &ext
		if parsed.Data != nil {
			if t, ok := parsed.Data["title"].(string); ok && t != "" {
				out.displayTitle = &t
			}
			if u, ok := parsed.Data["display_cover_url"].(string); ok && u != "" {
				out.displayCoverURL = &u
			}
		}
	case strings.HasPrefix(cardID, "custom:"):
		out.provider = "no_provider"
		out.sourceURL = &cardID
		if parsed.Data != nil {
			if t, ok := parsed.Data["title"].(string); ok && t != "" {
				out.displayTitle = &t
			}
			if u, ok := parsed.Data["display_cover_url"].(string); ok && u != "" {
				out.displayCoverURL = &u
			}
		}
	default:
		return resolvedTarget{}, fmt.Errorf("unsupported card_id")
	}
	if out.provider == "" && parsed.Provider != "" {
		out.provider = parsed.Provider
	}
	if out.provider == "" {
		out.provider = "no_provider"
	}
	return out, nil
}

func kinopoiskProviderMeta(title string, poster *string) map[string]any {
	data := map[string]any{"title": title}
	if poster != nil && *poster != "" {
		data["poster_url"] = *poster
	}
	return map[string]any{
		"provider": "kinopoisk",
		"data":     data,
	}
}

func resolveCategoryID(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, categoryID *int) (int, error) {
	if categoryID != nil && *categoryID > 0 {
		return *categoryID, nil
	}
	queries := db.New(pool)
	catID, err := queries.GetFirstUserCardCategoryID(ctx, pgconv.UUID(userID))
	if err == nil {
		return int(catID), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	catID, err = queries.InsertDefaultUserCardCategory(ctx, pgconv.UUID(userID))
	return int(catID), err
}

func assertNoRatedCard(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, target resolvedTarget) error {
	queries := db.New(pool)
	uid := pgconv.UUID(userID)
	var err error
	switch {
	case target.filmID != nil:
		f4, convErr := int4FromIntPtr(target.filmID)
		if convErr != nil {
			return convErr
		}
		_, err = queries.GetRatedUserCardMarkerByFilmID(ctx, db.GetRatedUserCardMarkerByFilmIDParams{
			UserID: uid,
			FilmID: f4,
		})
	case target.catalogItemID != nil:
		c4, convErr := int4FromIntPtr(target.catalogItemID)
		if convErr != nil {
			return convErr
		}
		_, err = queries.GetRatedUserCardMarkerByCatalogItemID(ctx, db.GetRatedUserCardMarkerByCatalogItemIDParams{
			UserID:        uid,
			CatalogItemID: c4,
		})
	case target.sourceURL != nil:
		_, err = queries.GetRatedUserCardMarkerBySourceURL(ctx, db.GetRatedUserCardMarkerBySourceURLParams{
			UserID:    uid,
			SourceUrl: textFromStringPtr(target.sourceURL),
		})
	case target.provider == "youtube" && target.externalID != nil:
		_, err = queries.GetRatedUserCardMarkerByProviderExternalID(ctx, db.GetRatedUserCardMarkerByProviderExternalIDParams{
			UserID:     uid,
			Provider:   "youtube",
			ExternalID: textFromStringPtr(target.externalID),
		})
	case target.provider == "rawg" && target.externalID != nil:
		_, err = queries.GetRatedUserCardMarkerByProviderExternalID(ctx, db.GetRatedUserCardMarkerByProviderExternalIDParams{
			UserID:     uid,
			Provider:   "rawg",
			ExternalID: textFromStringPtr(target.externalID),
		})
	case target.provider == "kinopoisk" && target.externalID != nil:
		_, err = queries.GetRatedUserCardMarkerByProviderExternalID(ctx, db.GetRatedUserCardMarkerByProviderExternalIDParams{
			UserID:     uid,
			Provider:   "kinopoisk",
			ExternalID: textFromStringPtr(target.externalID),
		})
	default:
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrMovieCardExists
}

func upsertPlannedCard(ctx context.Context, tx pgx.Tx, userID uuid.UUID, target resolvedTarget, company string, categoryID int, watchNote string) (int, error) {
	existingID, err := findPlannedCardID(ctx, tx, userID, target)
	if err != nil {
		return 0, err
	}
	txQueries := db.New(tx)
	if existingID > 0 {
		existingID32, convErr := safeint.Int32FromInt(existingID)
		if convErr != nil {
			return 0, convErr
		}
		catID32, convErr := safeint.Int32FromInt(categoryID)
		if convErr != nil {
			return 0, convErr
		}
		err = txQueries.UpdatePlannedUserCardMeta(ctx, db.UpdatePlannedUserCardMetaParams{
			ID:                 existingID32,
			Company:            company,
			UserCardCategoryID: catID32,
			WatchNote:          watchNote,
		})
		return existingID, err
	}
	f4, err := int4FromIntPtr(target.filmID)
	if err != nil {
		return 0, err
	}
	c4, err := int4FromIntPtr(target.catalogItemID)
	if err != nil {
		return 0, err
	}
	catID32, err := safeint.Int32FromInt(categoryID)
	if err != nil {
		return 0, err
	}
	plannedID32, err := txQueries.InsertPlannedUserCard(ctx, db.InsertPlannedUserCardParams{
		UserID:             pgconv.UUID(userID),
		FilmID:             f4,
		CatalogItemID:      c4,
		Provider:           target.provider,
		UserCardCategoryID: catID32,
		Company:            company,
		WatchNote:          watchNote,
		ExternalID:         textFromStringPtr(target.externalID),
		DisplayTitle:       textFromStringPtr(target.displayTitle),
		DisplayCoverUrl:    textFromStringPtr(target.displayCoverURL),
		SourceUrl:          textFromStringPtr(target.sourceURL),
	})
	plannedID := int(plannedID32)
	if err != nil {
		if isUniqueViolation(err, "") {
			return findPlannedCardID(ctx, tx, userID, target)
		}
		return 0, err
	}
	return plannedID, nil
}

func findPlannedCardID(ctx context.Context, q pgx.Tx, userID uuid.UUID, target resolvedTarget) (int, error) {
	queries := db.New(q)
	uid := pgconv.UUID(userID)
	var id int32
	var err error
	switch {
	case target.filmID != nil:
		f4, convErr := int4FromIntPtr(target.filmID)
		if convErr != nil {
			return 0, convErr
		}
		id, err = queries.GetPlannedUserCardIDByFilmID(ctx, db.GetPlannedUserCardIDByFilmIDParams{
			UserID: uid,
			FilmID: f4,
		})
	case target.catalogItemID != nil:
		c4, convErr := int4FromIntPtr(target.catalogItemID)
		if convErr != nil {
			return 0, convErr
		}
		id, err = queries.GetPlannedUserCardIDByCatalogItemID(ctx, db.GetPlannedUserCardIDByCatalogItemIDParams{
			UserID:        uid,
			CatalogItemID: c4,
		})
	case target.sourceURL != nil:
		id, err = queries.GetPlannedUserCardIDBySourceURL(ctx, db.GetPlannedUserCardIDBySourceURLParams{
			UserID:    uid,
			SourceUrl: textFromStringPtr(target.sourceURL),
		})
	case target.provider != "" && target.externalID != nil:
		id, err = queries.GetPlannedUserCardIDByProviderExternalID(ctx, db.GetPlannedUserCardIDByProviderExternalIDParams{
			UserID:     uid,
			Provider:   target.provider,
			ExternalID: textFromStringPtr(target.externalID),
		})
	default:
		return 0, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return int(id), err
}

func int4FromIntPtr(v *int) (pgtype.Int4, error) {
	if v == nil {
		return pgtype.Int4{}, nil
	}
	n, err := safeint.Int32FromInt(*v)
	if err != nil {
		return pgtype.Int4{}, err
	}
	return pgtype.Int4{Int32: n, Valid: true}, nil
}

func textFromStringPtr(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if constraint == "" || strings.Contains(pgErr.ConstraintName, constraint) {
			return true
		}
	}
	return false
}
