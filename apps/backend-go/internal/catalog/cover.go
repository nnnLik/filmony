package catalog

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EffectiveCardCoverURL is the poster URL clients should show (display cover, film poster, then game art).
func EffectiveCardCoverURL(displayCover, filmPoster, gameBackground *string) *string {
	if s := trimNonEmpty(displayCover); s != nil {
		return s
	}
	if s := trimNonEmpty(filmPoster); s != nil {
		return s
	}
	return trimNonEmpty(gameBackground)
}

func trimNonEmpty(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

// GameBackgroundImageForCatalogItem loads RAWG background_image for a catalog row linked to game.
func GameBackgroundImageForCatalogItem(ctx context.Context, pool *pgxpool.Pool, catalogItemID int) (*string, error) {
	if catalogItemID <= 0 {
		return nil, nil
	}
	var bg *string
	err := pool.QueryRow(ctx, `
SELECT g.background_image
FROM catalog_item ci
LEFT JOIN game g ON g.id = ci.game_id
WHERE ci.id = $1`, catalogItemID).Scan(&bg)
	if err != nil {
		return nil, err
	}
	return trimNonEmpty(bg), nil
}
