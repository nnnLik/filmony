package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/achievements"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
)

var achievementsCmd = &cobra.Command{
	Use:   "achievements",
	Short: "Achievement maintenance commands",
}

var achievementsRecalculateRarityCmd = &cobra.Command{
	Use:   "recalculate-rarity",
	Short: "Recompute global achievement rarity snapshots",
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
		if err := achievements.RecalculateRarity(context.Background(), pool.Queries, nil); err != nil {
			exitErr(err)
		}
		fmt.Println("achievement rarity recalculated")
	},
}

func init() {
	achievementsCmd.AddCommand(achievementsRecalculateRarityCmd)
	rootCmd.AddCommand(achievementsCmd)
}
