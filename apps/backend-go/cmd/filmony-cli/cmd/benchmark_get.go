package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/benchmark/getendpoints"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
)

var benchmarkGetEndpointsCmd = &cobra.Command{
	Use:   "get-endpoints",
	Short: "Benchmark GET API routes over HTTP (prod parity with legacy Python script)",
	Run: func(cmd *cobra.Command, _ []string) {
		cfg, err := config.Load()
		if err != nil {
			exitErr(err)
		}
		if cfg.DatabaseURL == "" {
			exitErr(fmt.Errorf("DATABASE_URL is required"))
		}
		baseURL := strings.TrimSpace(benchmarkBaseURL)
		if baseURL == "" {
			baseURL = strings.TrimSpace(os.Getenv("BENCHMARK_BASE_URL"))
		}
		if baseURL == "" {
			// Same container as filmony-api (healthcheck uses PORT).
			port := os.Getenv("PORT")
			if port == "" {
				port = "8080"
			}
			baseURL = "http://127.0.0.1:" + port
		}

		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			exitErr(err)
		}
		defer pool.Close()

		payload, err := getendpoints.Run(ctx, pool, getendpoints.RunOptions{
			ProfileSlug:       benchmarkProfileSlug,
			BenchmarkProfile:  benchmarkProfile,
			IterationsDefault: benchmarkIterations,
			BaseURL:           baseURL,
			OutPath:           benchmarkOut,
			JWTSecret:         cfg.AuthJWTSecret,
			LegacyASGISkips:   benchmarkLegacyASGISkips,
		})
		if err != nil {
			exitErr(err)
		}
		tested := 0
		for _, r := range payload.Results {
			if !r.Skipped {
				tested++
			}
		}
		fmt.Printf("done %s endpoints=%d tested=%d transport=%s base=%s\n",
			benchmarkOut, len(payload.Results), tested, payload.Meta.Transport, payload.Meta.BaseURL)
	},
}

var (
	benchmarkProfileSlug       string
	benchmarkProfile           string
	benchmarkIterations        int
	benchmarkOut               string
	benchmarkBaseURL           string
	benchmarkLegacyASGISkips   bool
)

var benchmarkCmd = &cobra.Command{
	Use:   "benchmark",
	Short: "HTTP benchmarks and diagnostics",
}

func init() {
	benchmarkGetEndpointsCmd.Flags().StringVar(&benchmarkProfileSlug, "user-profile-slug", "u83128ffb7116", "subject profile_slug")
	benchmarkGetEndpointsCmd.Flags().StringVar(&benchmarkProfile, "benchmark-profile", "short", "short|full iteration profile")
	benchmarkGetEndpointsCmd.Flags().IntVar(&benchmarkIterations, "iterations", 50, "iterations for full profile")
	benchmarkGetEndpointsCmd.Flags().StringVar(&benchmarkOut, "out", "/tmp/get-benchmark.json", "JSON output path (incremental + resume)")
	benchmarkGetEndpointsCmd.Flags().StringVar(&benchmarkBaseURL, "base-url", "", "API origin (default BENCHMARK_BASE_URL or http://127.0.0.1:$PORT)")
	benchmarkGetEndpointsCmd.Flags().BoolVar(&benchmarkLegacyASGISkips, "legacy-asgi-skips", false, "skip feed/global like Python ASGI in-process run")
	benchmarkCmd.AddCommand(benchmarkGetEndpointsCmd)
	rootCmd.AddCommand(benchmarkCmd)
}