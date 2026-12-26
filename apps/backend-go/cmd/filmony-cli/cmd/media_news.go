package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/medianews"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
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
		ctx := context.Background()
		changed, err := medianews.PollAllSources(ctx, pool.Pool)
		if err != nil {
			exitErr(err)
		}
		if changed {
			redisClient, rerr := platformredis.NewOptional(ctx, cfg.RedisURL)
			if rerr != nil {
				fmt.Fprintf(os.Stderr, "feed head bump skipped: %v\n", rerr)
			} else if redisClient != nil {
				defer redisClient.Close()
				globalhead.New(redisClient).Bump(ctx)
			}
		}
		fmt.Println("media news poll finished")
	},
}

func init() {
	mediaNewsCmd.AddCommand(mediaNewsPollCmd)
}
