package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/dbmigrate"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Apply SQL files in backend-go/db/migrations",
}

var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Apply pending forward SQL migrations",
	Run: func(_ *cobra.Command, _ []string) {
		if err := migrateUp(); err != nil {
			exitErr(err)
		}
	},
}

func init() {
	migrateCmd.AddCommand(migrateUpCmd)
	rootCmd.AddCommand(migrateCmd)
}

func migrateUp() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "db/migrations"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS schema_migrations (
  version text PRIMARY KEY,
  applied_at timestamptz NOT NULL DEFAULT now()
)`); err != nil {
		return err
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(matches)
	skipSeedMigrations := os.Getenv("INTEGRATION_SKIP_SEED_MIGRATIONS") == "1"
	for _, path := range matches {
		ver := filepath.Base(path)
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT true FROM schema_migrations WHERE version = $1`, ver).Scan(&exists); err == nil && exists {
			continue
		}
		if skipSeedMigrations && strings.Contains(ver, "_seed_") {
			if !exists {
				if _, err := pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, ver); err != nil {
					return err
				}
				fmt.Println("skipped seed", ver)
			}
			continue
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		upSQL := dbmigrate.GooseUpSQL(string(body))
		if upSQL == "" {
			return fmt.Errorf("%s: empty goose Up section", ver)
		}
		if _, err := pool.Exec(ctx, upSQL); err != nil {
			return fmt.Errorf("%s: %w", ver, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, ver); err != nil {
			return err
		}
		fmt.Println("applied", ver)
	}
	return nil
}
