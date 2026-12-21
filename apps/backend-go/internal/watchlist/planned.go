package watchlist

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PlannedCardResponse matches PlannedUserCardResponse.
type PlannedCardResponse struct {
	UserCardID int    `json:"user_card_id"`
	Company    string `json:"company"`
	CategoryID int    `json:"category_id"`
	WatchNote  string `json:"watch_note"`
}

// GetPlannedCard returns planned card metadata for prefill when rating from «Позже».
func GetPlannedCard(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	cardID *string,
	filmID *int,
	catalogItemID *int,
) (*PlannedCardResponse, error) {
	var (
		userCardID int
		company    string
		categoryID int
		watchNote  string
		err        error
	)
	if filmID != nil && catalogItemID != nil {
		err = pool.QueryRow(ctx, `
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND (film_id = $2 OR catalog_item_id = $3)
ORDER BY CASE WHEN film_id = $2 THEN 0 ELSE 1 END
LIMIT 1`, userID, *filmID, *catalogItemID).Scan(&userCardID, &company, &categoryID, &watchNote)
	} else if filmID != nil {
		err = pool.QueryRow(ctx, `
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND film_id = $2`, userID, *filmID).Scan(&userCardID, &company, &categoryID, &watchNote)
	} else if catalogItemID != nil {
		err = pool.QueryRow(ctx, `
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND catalog_item_id = $2`, userID, *catalogItemID).Scan(&userCardID, &company, &categoryID, &watchNote)
	} else if cardID != nil {
		err = queryPlannedByCardID(ctx, pool, userID, *cardID, &userCardID, &company, &categoryID, &watchNote)
	} else {
		return nil, nil
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if company == "" {
		company = "alone"
	}
	return &PlannedCardResponse{
		UserCardID: userCardID,
		Company:    company,
		CategoryID: categoryID,
		WatchNote:  watchNote,
	}, nil
}

func queryPlannedByCardID(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	cardID string,
	userCardID *int,
	company *string,
	categoryID *int,
	watchNote *string,
) error {
	switch {
	case strings.HasPrefix(cardID, "kp:"):
		externalID := strings.TrimPrefix(cardID, "kp:")
		return pool.QueryRow(ctx, `
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = 'kinopoisk' AND external_id = $2`,
			userID, externalID).Scan(userCardID, company, categoryID, watchNote)
	case strings.HasPrefix(cardID, "rawg:"):
		externalID := strings.TrimPrefix(cardID, "rawg:")
		return pool.QueryRow(ctx, `
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = 'rawg' AND external_id = $2`,
			userID, externalID).Scan(userCardID, company, categoryID, watchNote)
	case strings.HasPrefix(cardID, "custom:"):
		return pool.QueryRow(ctx, `
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND source_url = $2`,
			userID, cardID).Scan(userCardID, company, categoryID, watchNote)
	case strings.HasPrefix(cardID, "youtube:"):
		externalID := strings.TrimPrefix(cardID, "youtube:")
		return pool.QueryRow(ctx, `
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = 'youtube' AND external_id = $2`,
			userID, externalID).Scan(userCardID, company, categoryID, watchNote)
	default:
		return pgx.ErrNoRows
	}
}
