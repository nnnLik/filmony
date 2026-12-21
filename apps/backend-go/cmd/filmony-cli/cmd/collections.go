package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
)

var collectionsCmd = &cobra.Command{
	Use:   "collections",
	Short: "Collection maintenance commands",
}

var collectionsSeedDirectorsDryRun bool

var collectionsSeedDirectorsCmd = &cobra.Command{
	Use:   "seed-directors",
	Short: "Seed five director Kinopoisk collections and backfill user progress",
	Run: func(_ *cobra.Command, _ []string) {
		cfg, err := config.Load()
		if err != nil {
			exitErr(err)
		}
		if cfg.DatabaseURL == "" {
			fmt.Fprintln(os.Stderr, "DATABASE_URL required")
			os.Exit(1)
		}
		pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL)
		if err != nil {
			exitErr(err)
		}
		defer pool.Close()
		if err := collections.SeedFiveDirectors(context.Background(), pool.Pool, cfg, collections.SeedDirectorsOptions{
			DryRun: collectionsSeedDirectorsDryRun,
			Out:    os.Stdout,
		}); err != nil {
			exitErr(err)
		}
		if collectionsSeedDirectorsDryRun {
			fmt.Println("director collections seed dry-run finished")
		} else {
			fmt.Println("director collections seed finished")
		}
	},
}

var collectionsBackfillProgressDryRun bool

var collectionsBackfillProgressCmd = &cobra.Command{
	Use:   "backfill-progress",
	Short: "Backfill user_collection_progress for embedded director collections",
	Run: func(_ *cobra.Command, _ []string) {
		cfg, err := config.Load()
		if err != nil {
			exitErr(err)
		}
		if cfg.DatabaseURL == "" {
			fmt.Fprintln(os.Stderr, "DATABASE_URL required")
			os.Exit(1)
		}
		pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL)
		if err != nil {
			exitErr(err)
		}
		defer pool.Close()
		if err := collections.BackfillDirectorCollectionsProgress(context.Background(), pool.Pool, nil, collectionsBackfillProgressDryRun, os.Stdout); err != nil {
			exitErr(err)
		}
		if collectionsBackfillProgressDryRun {
			fmt.Println("director collections progress backfill dry-run finished")
		} else {
			fmt.Println("director collections progress backfill finished")
		}
	},
}

func init() {
	collectionsSeedDirectorsCmd.Flags().BoolVar(&collectionsSeedDirectorsDryRun, "dry-run", false, "Print planned changes without writing")
	collectionsBackfillProgressCmd.Flags().BoolVar(&collectionsBackfillProgressDryRun, "dry-run", false, "Print planned changes without writing")
	collectionsCmd.AddCommand(collectionsSeedDirectorsCmd)
	collectionsCmd.AddCommand(collectionsBackfillProgressCmd)
	rootCmd.AddCommand(collectionsCmd)
}
