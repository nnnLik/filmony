package support

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedReactionCatalog inserts three reaction types like test_reactions_routes.
func SeedReactionCatalog(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
INSERT INTO reaction_type (image_url, category_slug, asset_key, shortcode) VALUES
  ('https://example.com/a.png', 'pepe', 'reactions/pepe/a.png', 'a'),
  ('https://example.com/b.png', 'meme_pt1', 'reactions/meme_pt1/b.png', 'b'),
  ('https://example.com/c.png', 'cats', 'reactions/cats/c.png', 'c')
`)
	if err != nil {
		t.Fatalf("seed reactions: %v", err)
	}
}
