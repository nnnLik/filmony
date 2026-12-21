package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	"github.com/filmony/filmony/backend-go/internal/yearrecap"
)

var yearRecapCmd = &cobra.Command{
	Use:   "year-recap",
	Short: "Year recap maintenance commands",
}

var (
	precomputeYear        int
	precomputeDryRun      bool
	precomputeLimit       int
	precomputeForce       bool
	precomputeTelegramID  int64
	precomputeSleep       float64
	precomputeHasLimit    bool
	precomputeHasTelegram bool
)

var yearRecapPrecomputeCmd = &cobra.Command{
	Use:   "precompute",
	Short: "Precompute year recap snapshots for users with rated activity in a calendar year",
	PreRun: func(cmd *cobra.Command, _ []string) {
		precomputeHasLimit = cmd.Flags().Changed("limit")
		precomputeHasTelegram = cmd.Flags().Changed("telegram-user-id")
	},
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
		opt := yearrecap.PrecomputeOptions{
			Year:   precomputeYear,
			DryRun: precomputeDryRun,
			Force:  precomputeForce,
			Sleep:  time.Duration(precomputeSleep * float64(time.Second)),
		}
		if precomputeHasLimit {
			opt.Limit = &precomputeLimit
		}
		if precomputeHasTelegram {
			opt.TelegramUserID = &precomputeTelegramID
		}
		stats, err := yearrecap.RunPrecompute(context.Background(), pool.Pool, opt)
		if err != nil {
			exitErr(err)
		}
		fmt.Printf("done built=%d skipped=%d missing=%d errors=%d\n",
			stats.Built, stats.Skipped, stats.Missing, stats.Errors)
	},
}

func init() {
	yearRecapPrecomputeCmd.Flags().IntVar(&precomputeYear, "year", time.Now().UTC().Year(), "Calendar year to precompute")
	yearRecapPrecomputeCmd.Flags().BoolVar(&precomputeDryRun, "dry-run", false, "Log actions without writing")
	yearRecapPrecomputeCmd.Flags().IntVar(&precomputeLimit, "limit", 0, "Max users to process (optional)")
	yearRecapPrecomputeCmd.Flags().BoolVar(&precomputeForce, "force", false, "Delete and rebuild existing snapshots")
	yearRecapPrecomputeCmd.Flags().Int64Var(&precomputeTelegramID, "telegram-user-id", 0, "Only process this Telegram user id")
	yearRecapPrecomputeCmd.Flags().Float64Var(&precomputeSleep, "sleep", 0, "Seconds to sleep between users")
	yearRecapCmd.AddCommand(yearRecapPrecomputeCmd)
	rootCmd.AddCommand(yearRecapCmd)
}
