package catalog

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
)

// GameShortDescription truncates game copy for card synopses (matches catalog item detail).
func GameShortDescription(description *string) *string {
	if description == nil {
		return nil
	}
	text := strings.TrimSpace(*description)
	if text == "" {
		return nil
	}
	if len(text) <= 280 {
		return &text
	}
	trunc := strings.TrimSpace(text[:277]) + "…"
	return &trunc
}

// EnsureGameDescriptionFromRAWG loads description_raw from RAWG when the game row has none.
func EnsureGameDescriptionFromRAWG(ctx context.Context, pool *pgxpool.Pool, client *rawg.Client, gameID int) error {
	if client == nil || gameID <= 0 {
		return nil
	}
	var rawgID int
	var existing *string
	err := pool.QueryRow(ctx, `SELECT rawg_id, description FROM game WHERE id = $1`, gameID).Scan(&rawgID, &existing)
	if err != nil {
		return err
	}
	if existing != nil && strings.TrimSpace(*existing) != "" {
		return nil
	}
	detail, err := client.GetGame(rawgID)
	if err != nil {
		return err
	}
	desc := detail.PreferredDescription()
	if desc == nil {
		return nil
	}
	_, err = pool.Exec(ctx, `UPDATE game SET description = $2 WHERE id = $1`, gameID, *desc)
	return err
}

// EnsureGameDescriptionForCatalogItem enriches game copy before catalog item detail.
func EnsureGameDescriptionForCatalogItem(ctx context.Context, pool *pgxpool.Pool, client *rawg.Client, catalogItemID int) error {
	if client == nil || catalogItemID <= 0 {
		return nil
	}
	var gameID *int
	err := pool.QueryRow(ctx, `SELECT game_id FROM catalog_item WHERE id = $1`, catalogItemID).Scan(&gameID)
	if err != nil || gameID == nil || *gameID <= 0 {
		return nil
	}
	return EnsureGameDescriptionFromRAWG(ctx, pool, client, *gameID)
}

// EnsureGameDescriptionForUserCard loads game metadata for a rated card before detail hydration.
func EnsureGameDescriptionForUserCard(ctx context.Context, pool *pgxpool.Pool, client *rawg.Client, cardID int) error {
	if client == nil || cardID <= 0 {
		return nil
	}
	var gameID *int
	err := pool.QueryRow(ctx, `
SELECT ci.game_id
FROM user_card uc
JOIN catalog_item ci ON ci.id = uc.catalog_item_id
WHERE uc.id = $1`, cardID).Scan(&gameID)
	if err != nil || gameID == nil || *gameID <= 0 {
		return nil
	}
	return EnsureGameDescriptionFromRAWG(ctx, pool, client, *gameID)
}
