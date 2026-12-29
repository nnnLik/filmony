package support

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/kinopoisk"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
	platforms3 "github.com/filmony/filmony/backend-go/internal/platform/s3"
	transporthttp "github.com/filmony/filmony/backend-go/internal/transport/http"
	"github.com/filmony/filmony/backend-go/internal/transport/http/api"
)

func integrationLogger() *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("BACKEND_TEST_QUIET_HTTP") == "1" {
		level = slog.LevelWarn
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}

// HarnessOption mutates api.Deps before the test server starts.
type HarnessOption func(*api.Deps)

// WithCatalogProviderClients injects Kinopoisk/RAWG HTTP clients (e.g. httptest mock bases).
func WithCatalogProviderClients(kp *kinopoisk.Client, rg *rawg.Client) HarnessOption {
	return func(d *api.Deps) {
		d.Kinopoisk = kp
		d.RAWG = rg
	}
}

// WithReactionMedia sets RustFS reaction proxy configuration on deps.
func WithReactionMedia(cfg config.ReactionMedia) HarnessOption {
	return func(d *api.Deps) {
		d.Reaction = cfg
	}
}

// WithReactionGetter injects a mock object store for GET /api/reactions/asset.
func WithReactionGetter(getter platforms3.Getter) HarnessOption {
	return func(d *api.Deps) {
		d.ReactionGetter = getter
	}
}

// WithFeatureFlags sets feature flag env mirrors on deps.
func WithFeatureFlags(flags config.FeatureFlags) HarnessOption {
	return func(d *api.Deps) {
		d.Flags = flags
	}
}

// WithTelegramBotToken sets the bot token used for Telegram auth handlers.
func WithTelegramBotToken(token string) HarnessOption {
	return func(d *api.Deps) {
		d.TelegramBotToken = token
	}
}

// WithTelegramBotUsername sets the public bot @username for export/notification errors.
func WithTelegramBotUsername(username string) HarnessOption {
	return func(d *api.Deps) {
		d.TelegramBotUsername = username
	}
}

// WithTelegramAPIBase overrides the Telegram Bot API origin (tests).
func WithTelegramAPIBase(base string) HarnessOption {
	return func(d *api.Deps) {
		d.TelegramAPIBase = base
	}
}

// Harness is an integration test HTTP client + DB (INTEGRATION_DB_SCHEMA, default public).
type Harness struct {
	Server *httptest.Server
	Pool   *pgxpool.Pool
	Secret string
	Flags  config.FeatureFlags
}

// New resets DB schema, starts the Go API, and returns a harness.
func New(t *testing.T, opts ...HarnessOption) *Harness {
	t.Helper()
	if os.Getenv("SKIP_SCHEMA_RESET") != "1" {
		resetSchemaDocker(t)
	}

	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(testDatabaseURL())
	if err != nil {
		t.Fatalf("parse db url: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = testSchema()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if os.Getenv("SKIP_SCHEMA_RESET") == "1" {
		TruncateAll(t, pool)
	}

	pg := &postgres.Pool{Pool: pool, Queries: db.New(pool)}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = os.Getenv("CELERY_BROKER_URL")
	}
	redisClient, _ := platformredis.NewOptional(ctx, redisURL)

	feedHead := globalhead.New(redisClient)
	feedHead.ResetForIntegrationTests(ctx)

	logger := integrationLogger()
	deps := api.Deps{
		Logger:   logger,
		DB:       pg,
		Redis:    redisClient,
		FeedHead: feedHead,
		Flags:    config.FeatureFlags{},
		Auth: auth.MiddlewareConfig{
			JWTSecret:         jwtSecret(),
			SessionCookieName: "filmony_session",
		},
		CORSAllowOrigins: []string{
			"http://localhost:5176",
			"https://filmony.admin-garbata.lol",
		},
	}
	for _, opt := range opts {
		opt(&deps)
	}
	_ = deps.InitReactionStore()

	srv := transporthttp.NewServer(":0", logger, deps, nil)
	ht := httptest.NewServer(srv.Handler())
	t.Cleanup(ht.Close)

	return &Harness{Server: ht, Pool: pool, Secret: jwtSecret(), Flags: deps.Flags}
}

func resetSchemaDocker(t *testing.T) {
	t.Helper()
	if testDatabaseURL() == "" {
		t.Skip("DATABASE_TEST_URL not set")
	}
	schema := testSchema()
	root := repoRoot(t)
	script := filepath.Join(root, "apps/backend-go/scripts/ci_bootstrap_test_db.sh")
	cmd := exec.Command("bash", script)
	cmd.Dir = root
	cmd.Env = append(os.Environ(),
		"FILMONY_REPO_ROOT="+repoRoot(t),
		"DATABASE_TEST_URL="+testDatabaseURL(),
		"INTEGRATION_DB_SCHEMA="+schema,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bootstrap schema %s: %v\n%s", schema, err, out)
	}
}

// GET performs an authenticated or anonymous GET against the test server.
func (h *Harness) GET(t *testing.T, path string, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, h.Server.URL+path, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get %s: %v", path, err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// POSTJSON performs POST with application/json body against the test server.
func (h *Harness) POSTJSON(t *testing.T, path, body string) *http.Response {
	t.Helper()
	return h.POSTJSONAuth(t, path, body, "")
}

// POSTJSONAuth performs authenticated POST with application/json body.
func (h *Harness) POSTJSONAuth(t *testing.T, path, body, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, h.Server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// PATCHJSONAuth performs authenticated PATCH with application/json body.
func (h *Harness) PATCHJSONAuth(t *testing.T, path, body, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPatch, h.Server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("patch %s: %v", path, err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// InsertUser creates a minimal user row and returns id + bearer token.
func (h *Harness) InsertUser(t *testing.T, telegramUserID int64) (uuid.UUID, string) {
	t.Helper()
	id := uuid.New()
	slug := fmt.Sprintf("u%d", telegramUserID)
	_, err := h.Pool.Exec(context.Background(), `
INSERT INTO "user" (id, telegram_user_id, profile_slug, username, first_name)
VALUES ($1, $2, $3, $4, $5)`,
		id, telegramUserID, slug, fmt.Sprintf("user%d", telegramUserID), "Test")
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	tok, err := auth.IssueSessionJWT(h.Secret, id, 3600)
	if err != nil {
		t.Fatalf("jwt: %v", err)
	}
	return id, tok
}

// TodayUTC for streak tests.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "docker-compose.yml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root (docker-compose.yml) not found")
		}
		dir = parent
	}
}

func TodayUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}
