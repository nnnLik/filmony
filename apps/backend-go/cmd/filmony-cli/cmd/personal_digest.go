package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/personaldigest"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
)

var personalDigestCmd = &cobra.Command{
	Use:   "personal-digest",
	Short: "Personal digest cron commands (weekly / monthly)",
}

var personalDigestWeeklyCmd = &cobra.Command{
	Use:   "weekly",
	Short: "Send weekly personal digest",
	Run: func(_ *cobra.Command, _ []string) {
		runPersonalDigestBatch(true)
	},
}

var personalDigestMonthlyCmd = &cobra.Command{
	Use:   "monthly",
	Short: "Send monthly personal digest",
	Run: func(_ *cobra.Command, _ []string) {
		runPersonalDigestBatch(false)
	},
}

func runPersonalDigestBatch(weekly bool) {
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
	if weekly {
		err = personaldigest.RunWeeklyBatch(ctx, pool.Pool, cfg.TelegramBotToken, cfg.TelegramBotUsername)
	} else {
		err = personaldigest.RunMonthlyBatch(ctx, pool.Pool, cfg.TelegramBotToken, cfg.TelegramBotUsername)
	}
	if err != nil {
		exitErr(err)
	}
	fmt.Println("personal digest batch finished")
}

func init() {
	personalDigestCmd.AddCommand(personalDigestWeeklyCmd)
	personalDigestCmd.AddCommand(personalDigestMonthlyCmd)
}
