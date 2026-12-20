package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/medianews"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
)

var mediaNewsCmd = &cobra.Command{
	Use:   "media-news",
	Short: "Media news RSS poll commands",
}

var mediaNewsPollCmd = &cobra.Command{
	Use:   "poll",
	Short: "Poll enabled media news RSS sources",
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
		if err := medianews.PollAllSources(context.Background(), pool.Pool); err != nil {
			exitErr(err)
		}
		fmt.Println("media news poll finished")
	},
}

func init() {
	mediaNewsCmd.AddCommand(mediaNewsPollCmd)
}
