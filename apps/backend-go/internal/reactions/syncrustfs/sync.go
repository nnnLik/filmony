package syncrustfs

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/consts/reactiontabs"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/s3"
)

// Options control RustFS upload and optional reaction_type upsert.
type Options struct {
	EmojiRoot        string
	DryRun           bool
	SkipExisting     bool
	SyncDB           bool
	ImageURLTemplate string
}

// Uploaded row metadata for DB sync.
type Uploaded struct {
	CategorySlug string
	Filename     string
	AssetKey     string
}

// Run uploads pack files and optionally upserts reaction_type rows.
func Run(ctx context.Context, cfg config.ReactionMedia, databaseURL string, opts Options) (int, error) {
	root := strings.TrimSpace(opts.EmojiRoot)
	if root == "" {
		return 0, fmt.Errorf("emoji root required")
	}
	if _, err := os.Stat(root); err != nil {
		return 0, fmt.Errorf("emoji root: %w", err)
	}

	var client *s3.ReactionClient
	if !opts.DryRun {
		cl, err := s3.NewReactionClientFromConfig(cfg)
		if err != nil {
			return 0, err
		}
		if cl == nil || cl.Minio() == nil {
			return 0, fmt.Errorf("RustFS client not configured (RUSTFS_INTERNAL_BASE_URL / keys)")
		}
		client = cl
		if err := client.EnsureBucket(ctx); err != nil {
			return 0, err
		}
	}

	var uploaded []Uploaded
	count := 0
	for _, tab := range reactiontabs.Order {
		dir := filepath.Join(root, tab.EmojiDir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Fprintf(os.Stderr, "skip missing dir: %s\n", dir)
				continue
			}
			return count, err
		}
		for _, ent := range entries {
			if ent.IsDir() {
				continue
			}
			name := ent.Name()
			ext := strings.ToLower(filepath.Ext(name))
			if ext != ".png" && ext != ".gif" && ext != ".webp" && ext != ".jpg" && ext != ".jpeg" {
				continue
			}
			key := fmt.Sprintf("reactions/%s/%s", tab.Slug, name)
			u := Uploaded{CategorySlug: tab.Slug, Filename: name, AssetKey: key}
			if opts.DryRun {
				fmt.Printf("would upload: s3://%s/%s\n", cfg.RustfsBucket, key)
				uploaded = append(uploaded, u)
				count++
				continue
			}
			if opts.SkipExisting {
				exists, err := client.ObjectExists(ctx, key)
				if err != nil {
					return count, err
				}
				if exists {
					fmt.Printf("SKIP exists: %s\n", key)
					uploaded = append(uploaded, u)
					continue
				}
			}
			path := filepath.Join(dir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				return count, err
			}
			ctype := mime.TypeByExtension(ext)
			if ctype == "" {
				ctype = "application/octet-stream"
			}
			if _, err := client.PutObject(ctx, key, ctype, data); err != nil {
				return count, fmt.Errorf("upload %s: %w", key, err)
			}
			fmt.Printf("OK %s\n", key)
			uploaded = append(uploaded, u)
			count++
		}
	}

	if opts.SyncDB {
		if strings.TrimSpace(databaseURL) == "" {
			return count, fmt.Errorf("DATABASE_URL required with --sync-db")
		}
		pool, err := pgxpool.New(ctx, databaseURL)
		if err != nil {
			return count, err
		}
		defer pool.Close()
		if err := upsertReactionTypes(ctx, pool, uploaded, opts.ImageURLTemplate); err != nil {
			return count, err
		}
		fmt.Printf("db: upserted %d reaction_type row(s)\n", len(uploaded))
	}

	return count, nil
}

func upsertReactionTypes(ctx context.Context, pool *pgxpool.Pool, rows []Uploaded, imageURLTemplate string) error {
	used := map[string]struct{}{}
	existingRows, err := pool.Query(ctx, `SELECT shortcode FROM reaction_type WHERE shortcode IS NOT NULL AND shortcode <> ''`)
	if err != nil {
		return err
	}
	defer existingRows.Close()
	for existingRows.Next() {
		var sc string
		if err := existingRows.Scan(&sc); err != nil {
			return err
		}
		used[sc] = struct{}{}
	}
	if err := existingRows.Err(); err != nil {
		return err
	}

	const q = `
INSERT INTO reaction_type (image_url, category_slug, asset_key, shortcode)
VALUES ($1, $2, $3, $4)
ON CONFLICT (asset_key) DO UPDATE SET
  image_url = EXCLUDED.image_url,
  category_slug = EXCLUDED.category_slug,
  shortcode = COALESCE(reaction_type.shortcode, EXCLUDED.shortcode)`

	for _, row := range rows {
		var imageURL string
		if strings.TrimSpace(imageURLTemplate) != "" {
			imageURL = strings.ReplaceAll(imageURLTemplate, "{asset_key}", row.AssetKey)
		} else {
			imageURL = row.AssetKey
		}
		var existingShort *string
		err := pool.QueryRow(ctx, `SELECT shortcode FROM reaction_type WHERE asset_key = $1`, row.AssetKey).Scan(&existingShort)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		shortcode := ""
		if existingShort != nil && strings.TrimSpace(*existingShort) != "" {
			shortcode = strings.TrimSpace(*existingShort)
		} else {
			shortcode = allocateShortcode(row.Filename, row.CategorySlug, used)
		}
		if _, err := pool.Exec(ctx, q, imageURL, row.CategorySlug, row.AssetKey, shortcode); err != nil {
			return err
		}
	}
	return nil
}

func allocateShortcode(filename, categorySlug string, used map[string]struct{}) string {
	stem := strings.TrimSuffix(filename, filepath.Ext(filename))
	base := stem
	if i := strings.LastIndex(stem, "-"); i >= 0 && i < len(stem)-1 {
		base = stem[i+1:]
	}
	base = strings.ToLower(strings.TrimSpace(base))
	if base == "" {
		base = "r"
	}
	candidate := base
	for n := 2; ; n++ {
		if _, ok := used[candidate]; !ok {
			used[candidate] = struct{}{}
			return candidate
		}
		candidate = fmt.Sprintf("%s_%s_%d", base, categorySlug, n)
	}
}
