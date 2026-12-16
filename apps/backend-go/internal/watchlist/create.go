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
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCardReferenceRequired = errors.New("card reference required")
	ErrFilmNotFound          = errors.New("film not found")
	ErrCatalogItemNotFound   = errors.New("catalog item not found")
	ErrDuplicateEntry        = errors.New("watchlist entry already exists")
	ErrMovieCardExists       = errors.New("movie card already exists")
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

	var entryID int
	err = tx.QueryRow(ctx, `
INSERT INTO watchlist_entry (user_id, card_id, provider_meta, watch_tag, watch_with_user_ids)
VALUES ($1, $2, $3::json, $4, $5::json)
RETURNING id`,
		in.UserID, target.cardID, target.providerMeta, in.WatchTag, watchWithJSON).Scan(&entryID)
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
	var kp int
	var title string
	var poster *string
	err := pool.QueryRow(ctx, `
SELECT kinopoisk_id, title, poster_url FROM film WHERE id = $1`, filmID).Scan(&kp, &title, &poster)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resolvedTarget{}, ErrFilmNotFound
		}
		return resolvedTarget{}, err
	}
	cardID := CardIDForKinopoisk(kp)
	ext := strconv.Itoa(kp)
	meta, err := json.Marshal(kinopoiskProviderMeta(title, poster))
	if err != nil {
		return resolvedTarget{}, err
	}
	var catalogID *int
	var cid int
	if err := pool.QueryRow(ctx, `SELECT id FROM catalog_item WHERE film_id = $1 LIMIT 1`, filmID).Scan(&cid); err == nil {
		catalogID = &cid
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
	var provider, externalID string
	var filmID *int
	err := pool.QueryRow(ctx, `
SELECT provider, external_id, film_id FROM catalog_item WHERE id = $1`, catalogItemID).Scan(&provider, &externalID, &filmID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resolvedTarget{}, ErrCatalogItemNotFound
		}
		return resolvedTarget{}, err
	}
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
			var title string
			var poster *string
			_ = pool.QueryRow(ctx, `SELECT title, poster_url FROM film WHERE id = $1`, *filmID).Scan(&title, &poster)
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
		cardID:          cardID,
		providerMeta:    meta,
		provider:        provider,
		externalID:      &ext,
		filmID:          filmID,
		catalogItemID:   &catalogID,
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
		if kp, err := strconv.Atoi(ext); err == nil {
			var fid int
			if err := pool.QueryRow(ctx, `SELECT id FROM film WHERE kinopoisk_id = $1`, kp).Scan(&fid); err == nil {
				out.filmID = &fid
				var cid int
				if err := pool.QueryRow(ctx, `SELECT id FROM catalog_item WHERE film_id = $1 LIMIT 1`, fid).Scan(&cid); err == nil {
					out.catalogItemID = &cid
				}
			}
		}
	case strings.HasPrefix(cardID, "rawg:"):
		out.provider = "rawg"
		ext := strings.TrimPrefix(cardID, "rawg:")
		out.externalID = &ext
		_ = pool.QueryRow(ctx, `SELECT id, film_id FROM catalog_item WHERE provider = 'rawg' AND external_id = $1`, ext).Scan(&out.catalogItemID, &out.filmID)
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
	var catID int
	err := pool.QueryRow(ctx, `SELECT id FROM user_card_category WHERE user_id = $1 ORDER BY id LIMIT 1`, userID).Scan(&catID)
	if err == nil {
		return catID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	err = pool.QueryRow(ctx, `INSERT INTO user_card_category (user_id, name) VALUES ($1,'Основная') RETURNING id`, userID).Scan(&catID)
	return catID, err
}

func assertNoRatedCard(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, target resolvedTarget) error {
	var exists int
	var err error
	switch {
	case target.filmID != nil:
		err = pool.QueryRow(ctx, `
SELECT 1 FROM user_card
WHERE user_id = $1 AND film_id = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1`, userID, *target.filmID).Scan(&exists)
	case target.catalogItemID != nil:
		err = pool.QueryRow(ctx, `
SELECT 1 FROM user_card
WHERE user_id = $1 AND catalog_item_id = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1`, userID, *target.catalogItemID).Scan(&exists)
	case target.sourceURL != nil:
		err = pool.QueryRow(ctx, `
SELECT 1 FROM user_card
WHERE user_id = $1 AND source_url = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1`, userID, *target.sourceURL).Scan(&exists)
	case target.provider == "youtube" && target.externalID != nil:
		err = pool.QueryRow(ctx, `
SELECT 1 FROM user_card
WHERE user_id = $1 AND provider = 'youtube' AND external_id = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1`, userID, *target.externalID).Scan(&exists)
	case target.provider == "rawg" && target.externalID != nil:
		err = pool.QueryRow(ctx, `
SELECT 1 FROM user_card
WHERE user_id = $1 AND provider = 'rawg' AND external_id = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1`, userID, *target.externalID).Scan(&exists)
	case target.provider == "kinopoisk" && target.externalID != nil:
		err = pool.QueryRow(ctx, `
SELECT 1 FROM user_card
WHERE user_id = $1 AND provider = 'kinopoisk' AND external_id = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1`, userID, *target.externalID).Scan(&exists)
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
	if existingID > 0 {
		_, err = tx.Exec(ctx, `
UPDATE user_card SET
  company = $2,
  user_card_category_id = $3,
  watch_note = $4,
  updated_at = now()
WHERE id = $1`, existingID, company, categoryID, watchNote)
		return existingID, err
	}
	var catalogArg any
	if target.catalogItemID != nil {
		catalogArg = *target.catalogItemID
	}
	var plannedID int
	err = tx.QueryRow(ctx, `
INSERT INTO user_card (
  user_id, film_id, catalog_item_id, provider, user_card_category_id,
  rating, company, mood_before, mood_after, watch_note, external_id,
  display_title, display_cover_url, source_url, is_planned
) VALUES (
  $1, $2, $3, $4, $5,
  0, $6, 'relax', 'relax', $7, $8,
  $9, $10, $11, TRUE
)
RETURNING id`,
		userID, target.filmID, catalogArg, target.provider, categoryID,
		company, watchNote, target.externalID,
		target.displayTitle, target.displayCoverURL, target.sourceURL,
	).Scan(&plannedID)
	if err != nil {
		if isUniqueViolation(err, "") {
			return findPlannedCardID(ctx, tx, userID, target)
		}
		return 0, err
	}
	return plannedID, nil
}

func findPlannedCardID(ctx context.Context, q pgx.Tx, userID uuid.UUID, target resolvedTarget) (int, error) {
	var id int
	var err error
	switch {
	case target.filmID != nil:
		err = q.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND film_id = $2
LIMIT 1`, userID, *target.filmID).Scan(&id)
	case target.catalogItemID != nil:
		err = q.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND catalog_item_id = $2
LIMIT 1`, userID, *target.catalogItemID).Scan(&id)
	case target.sourceURL != nil:
		err = q.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND source_url = $2
LIMIT 1`, userID, *target.sourceURL).Scan(&id)
	case target.provider != "" && target.externalID != nil:
		err = q.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = $2 AND external_id = $3
LIMIT 1`, userID, target.provider, *target.externalID).Scan(&id)
	default:
		return 0, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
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