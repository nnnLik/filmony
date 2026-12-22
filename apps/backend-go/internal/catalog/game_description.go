package catalog

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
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
	queries := db.New(pool)
	gameID32, err := safeint.Int32FromInt(gameID)
	if err != nil {
		return err
	}
	row, err := queries.GetGameRawgIDAndDescription(ctx, gameID32)
	if err != nil {
		return err
	}
	existing := pgconv.TextPtr(row.Description)
	if existing != nil && strings.TrimSpace(*existing) != "" {
		return nil
	}
	detail, err := client.GetGame(int(row.RawgID))
	if err != nil {
		return err
	}
	desc := detail.PreferredDescription()
	if desc == nil {
		return nil
	}
	return queries.UpdateGameDescription(ctx, db.UpdateGameDescriptionParams{
		ID:          gameID32,
		Description: pgtypeText(*desc),
	})
}

// EnsureGameDescriptionForCatalogItem enriches game copy before catalog item detail.
func EnsureGameDescriptionForCatalogItem(ctx context.Context, pool *pgxpool.Pool, client *rawg.Client, catalogItemID int) error {
	if client == nil || catalogItemID <= 0 {
		return nil
	}
	catalogID32, err := safeint.Int32FromInt(catalogItemID)
	if err != nil {
		return err
	}
	gameID, err := db.New(pool).GetCatalogItemGameID(ctx, catalogID32)
	if err != nil || !gameID.Valid || gameID.Int32 <= 0 {
		return nil
	}
	return EnsureGameDescriptionFromRAWG(ctx, pool, client, int(gameID.Int32))
}

// EnsureGameDescriptionForUserCard loads game metadata for a rated card before detail hydration.
func EnsureGameDescriptionForUserCard(ctx context.Context, pool *pgxpool.Pool, client *rawg.Client, cardID int) error {
	if client == nil || cardID <= 0 {
		return nil
	}
	cardID32, err := safeint.Int32FromInt(cardID)
	if err != nil {
		return err
	}
	gameID, err := db.New(pool).GetGameIDByUserCardID(ctx, cardID32)
	if err != nil || !gameID.Valid || gameID.Int32 <= 0 {
		return nil
	}
	return EnsureGameDescriptionFromRAWG(ctx, pool, client, int(gameID.Int32))
}

func pgtypeText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: true}
}
