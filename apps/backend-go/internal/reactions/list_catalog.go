package reactions

import (
	"context"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/consts/reactiontabs"
)

type CatalogItem struct {
	ID           int    `json:"id"`
	ImageURL     string `json:"image_url"`
	CategorySlug string `json:"category_slug"`
	AssetKey     string `json:"asset_key"`
	Shortcode    string `json:"shortcode"`
}

type CatalogTab struct {
	CategorySlug string        `json:"category_slug"`
	Label        string        `json:"label"`
	Items        []CatalogItem `json:"items"`
}

type CatalogGrouped struct {
	Tabs []CatalogTab `json:"tabs"`
}

type reactionRow struct {
	id           int
	imageURL     string
	categorySlug string
	assetKey     string
	shortcode    string
}

// ListCatalogGrouped loads reaction_type rows and groups like ListReactionCatalogGroupedService.
func ListCatalogGrouped(ctx context.Context, pool *pgxpool.Pool, publicBase, rustfsInternal string) (CatalogGrouped, error) {
	const q = `SELECT id, image_url, category_slug, asset_key, shortcode FROM reaction_type ORDER BY id ASC`
	rows, err := pool.Query(ctx, q)
	if err != nil {
		return CatalogGrouped{}, err
	}
	defer rows.Close()

	known := make(map[string]struct{}, len(reactiontabs.Order))
	for _, t := range reactiontabs.Order {
		known[t.Slug] = struct{}{}
	}
	byCat := map[string][]reactionRow{}
	var misc []reactionRow

	for rows.Next() {
		var r reactionRow
		if err := rows.Scan(&r.id, &r.imageURL, &r.categorySlug, &r.assetKey, &r.shortcode); err != nil {
			return CatalogGrouped{}, err
		}
		slug := stringsTrim(r.categorySlug)
		if _, ok := known[slug]; ok {
			byCat[slug] = append(byCat[slug], r)
		} else {
			misc = append(misc, r)
		}
	}
	if err := rows.Err(); err != nil {
		return CatalogGrouped{}, err
	}

	var tabs []CatalogTab
	for _, tab := range reactiontabs.Order {
		bucket := byCat[tab.Slug]
		sort.Slice(bucket, func(i, j int) bool {
			if bucket[i].assetKey != bucket[j].assetKey {
				return bucket[i].assetKey < bucket[j].assetKey
			}
			return bucket[i].id < bucket[j].id
		})
		tabs = append(tabs, CatalogTab{
			CategorySlug: tab.Slug,
			Label:        tab.LabelRU,
			Items:        mapItems(bucket, publicBase, rustfsInternal),
		})
	}
	if len(misc) > 0 {
		sort.Slice(misc, func(i, j int) bool {
			if misc[i].assetKey != misc[j].assetKey {
				return misc[i].assetKey < misc[j].assetKey
			}
			return misc[i].id < misc[j].id
		})
		tabs = append(tabs, CatalogTab{
			CategorySlug: "misc",
			Label:        "Без группы",
			Items:        mapItems(misc, publicBase, rustfsInternal),
		})
	}
	if tabs == nil {
		tabs = []CatalogTab{}
	}
	return CatalogGrouped{Tabs: tabs}, nil
}

func mapItems(rows []reactionRow, publicBase, rustfsInternal string) []CatalogItem {
	out := make([]CatalogItem, 0, len(rows))
	for _, r := range rows {
		ak := r.assetKey
		out = append(out, CatalogItem{
			ID:           r.id,
			ImageURL:     ResolveMediaURL(&ak, r.imageURL, publicBase, rustfsInternal),
			CategorySlug: r.categorySlug,
			AssetKey:     r.assetKey,
			Shortcode:    r.shortcode,
		})
	}
	return out
}

func stringsTrim(s string) string {
	i, j := 0, len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t') {
		j--
	}
	return s[i:j]
}
