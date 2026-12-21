package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/reactions/syncrustfs"
)

var reactionsCmd = &cobra.Command{
	Use:   "reactions",
	Short: "Reaction media maintenance",
}

var reactionsSyncRustfsFlags struct {
	dryRun           bool
	skipExisting     bool
	syncDB           bool
	emojiRoot        string
	endpoint         string
	bucket           string
	imageURLTemplate string
	databaseURL      string
}

var reactionsSyncRustfsCmd = &cobra.Command{
	Use:   "sync-rustfs",
	Short: "Upload emoji packs to RustFS and optionally upsert reaction_type",
	Run: func(_ *cobra.Command, _ []string) {
		cfg, err := config.Load()
		if err != nil {
			exitErr(err)
		}
		if reactionsSyncRustfsFlags.endpoint != "" {
			cfg.ReactionMedia.RustfsInternalBaseURL = reactionsSyncRustfsFlags.endpoint
		} else if ep := strings.TrimSpace(os.Getenv("RUSTFS_ENDPOINT")); ep != "" {
			cfg.ReactionMedia.RustfsInternalBaseURL = ep
		}
		if reactionsSyncRustfsFlags.bucket != "" {
			cfg.ReactionMedia.RustfsBucket = reactionsSyncRustfsFlags.bucket
		}
		root := reactionsSyncRustfsFlags.emojiRoot
		if root == "" {
			if repo := strings.TrimSpace(os.Getenv("FILMONY_REPO_ROOT")); repo != "" {
				root = repo + "/emoji"
			} else {
				root = "../emoji"
			}
		}
		dsn := reactionsSyncRustfsFlags.databaseURL
		if dsn == "" {
			dsn = os.Getenv("DATABASE_URL")
		}
		if reactionsSyncRustfsFlags.dryRun && reactionsSyncRustfsFlags.syncDB {
			fmt.Fprintln(os.Stderr, "cannot use --dry-run with --sync-db")
			os.Exit(1)
		}
		n, err := syncrustfs.Run(context.Background(), cfg.ReactionMedia, dsn, syncrustfs.Options{
			EmojiRoot:        root,
			DryRun:           reactionsSyncRustfsFlags.dryRun,
			SkipExisting:     reactionsSyncRustfsFlags.skipExisting,
			SyncDB:           reactionsSyncRustfsFlags.syncDB,
			ImageURLTemplate: reactionsSyncRustfsFlags.imageURLTemplate,
		})
		if err != nil {
			exitErr(err)
		}
		fmt.Printf("done: %d object(s)\n", n)
	},
}

func init() {
	reactionsSyncRustfsCmd.Flags().BoolVar(&reactionsSyncRustfsFlags.dryRun, "dry-run", false, "Print keys only")
	reactionsSyncRustfsCmd.Flags().BoolVar(&reactionsSyncRustfsFlags.skipExisting, "skip-existing", false, "Skip objects that already exist in the bucket")
	reactionsSyncRustfsCmd.Flags().BoolVar(&reactionsSyncRustfsFlags.syncDB, "sync-db", false, "Upsert reaction_type rows after upload")
	reactionsSyncRustfsCmd.Flags().StringVar(&reactionsSyncRustfsFlags.emojiRoot, "emoji-root", "", "Path to emoji/ (default: FILMONY_REPO_ROOT/emoji or ../emoji)")
	reactionsSyncRustfsCmd.Flags().StringVar(&reactionsSyncRustfsFlags.endpoint, "endpoint", "", "RustFS S3 endpoint (default: RUSTFS_ENDPOINT or RUSTFS_INTERNAL_BASE_URL)")
	reactionsSyncRustfsCmd.Flags().StringVar(&reactionsSyncRustfsFlags.bucket, "bucket", "", "Bucket name (default: RUSTFS_BUCKET)")
	reactionsSyncRustfsCmd.Flags().StringVar(&reactionsSyncRustfsFlags.imageURLTemplate, "image-url-template", "", "Optional image_url template with {asset_key}")
	reactionsSyncRustfsCmd.Flags().StringVar(&reactionsSyncRustfsFlags.databaseURL, "database-url", "", "Postgres URL for --sync-db")
	reactionsCmd.AddCommand(reactionsSyncRustfsCmd)
	rootCmd.AddCommand(reactionsCmd)
}
