package cmd

import (
	"context"
	"fmt"
	"github.com/spf13/cobra"
	"os"

	"github.com/filmony/filmony/backend-go/internal/personaldigest"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
)

var personalDigestCmd = &cobra.Command{
	Use:   "personal-digest",
	Short: "Monthly personal digest cron",
}

var personalDigestMonthlyUsernames []string

var personalDigestMonthlyCmd = &cobra.Command{
	Use:   "monthly",
	Short: "Send monthly personal digest",
	Run: func(_ *cobra.Command, _ []string) {
		runPersonalDigestBatch()
	},
}

func runPersonalDigestBatch() {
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
	ctx := context.Background()
	opts := personaldigest.MonthlyBatchOptions{
		OnlyUsernames: personaldigest.MergeOnlyUsernames(personalDigestMonthlyUsernames, os.Getenv("PERSONAL_DIGEST_MONTHLY_ONLY_USERNAMES")),
	}
	if err := personaldigest.RunMonthlyBatch(ctx, pool.Pool, cfg.TelegramBotToken, cfg.TelegramBotUsername, opts); err != nil {
		exitErr(err)
	}
	fmt.Println("personal digest batch finished")
}

func init() {
	personalDigestMonthlyCmd.Flags().StringSliceVar(
		&personalDigestMonthlyUsernames,
		"username",
		nil,
		"Only process due recipients with these Telegram usernames (repeatable; also PERSONAL_DIGEST_MONTHLY_ONLY_USERNAMES)",
	)
	personalDigestCmd.AddCommand(personalDigestMonthlyCmd)
}
