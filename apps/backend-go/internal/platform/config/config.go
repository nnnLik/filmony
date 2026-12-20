package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// FeatureFlags mirrors Python FeatureFlagSettings (env aliases).
type FeatureFlags struct {
	YearRecapEnabled         bool
	YearRecapPublicEnabled   bool
	YearRecapMusicEnabled    bool
	YearRecapDetailsEnabled  bool
	YearRecapShareEnabled    bool
	YearRecapTelegramEnabled bool
}

// Kinopoisk mirrors Python KinopoiskSettings.
type Kinopoisk struct {
	APIKey  string
	BaseURL string
}

// Rawg mirrors Python RawgSettings.
type Rawg struct {
	APIKey  string
	BaseURL string
}

// ReactionMedia mirrors Python ReactionMediaSettings.
type ReactionMedia struct {
	PublicBaseURL         string
	RustfsInternalBaseURL string
	RustfsBucket          string
	RustfsAccessKey       string
	RustfsSecretKey       string
}

// Config holds process-wide settings loaded from the environment.
type Config struct {
	HTTPAddr               string
	DatabaseURL            string
	RedisURL               string
	LogLevel               string
	S3Endpoint             string
	S3AccessKey            string
	S3SecretKey            string
	S3Bucket               string
	AppEnv                 string
	AuthJWTSecret          string
	SessionCookieName      string
	SessionMaxAgeSeconds   int64
	FeatureFlags           FeatureFlags
	ReactionMedia          ReactionMedia
	Kinopoisk              Kinopoisk
	Rawg                   Rawg
	TelegramBotToken       string
	TelegramBotUsername    string
	SentryDSN              string
	SentryRelease          string
	SentryTracesSampleRate float64
	FrontendSentryDSN      string
	CORSAllowOrigins       []string
	CORSAllowCredentials   bool
}

// IsProduction reports whether the app runs in a production-like environment.
func (c Config) IsProduction() bool {
	switch strings.ToLower(strings.TrimSpace(c.AppEnv)) {
	case "production", "prod":
		return true
	default:
		return false
	}
}

// Load reads configuration from environment variables with sensible defaults for local dev.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:             envOr("HTTP_ADDR", ":8080"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		RedisURL:             envOr("REDIS_URL", os.Getenv("CELERY_BROKER_URL")),
		LogLevel:             envOr("LOG_LEVEL", "info"),
		S3Endpoint:           os.Getenv("S3_ENDPOINT"),
		S3AccessKey:          os.Getenv("S3_ACCESS_KEY"),
		S3SecretKey:          os.Getenv("S3_SECRET_KEY"),
		S3Bucket:             os.Getenv("S3_BUCKET"),
		AppEnv:               envOr("APP_ENV", envOr("ENV", "development")),
		AuthJWTSecret:        envOr("AUTH_JWT_SECRET", "development-only-change-me-32chars!!"),
		SessionCookieName:    envOr("SESSION_COOKIE_NAME", "filmony_session"),
		SessionMaxAgeSeconds: envInt64("SESSION_MAX_AGE_SECONDS", 604800),
		FeatureFlags: FeatureFlags{
			YearRecapEnabled:         envBool("YEAR_RECAP_ENABLED", false),
			YearRecapPublicEnabled:   envBool("YEAR_RECAP_PUBLIC_ENABLED", false),
			YearRecapMusicEnabled:    envBool("YEAR_RECAP_MUSIC_ENABLED", false),
			YearRecapDetailsEnabled:  envBool("YEAR_RECAP_DETAILS_ENABLED", false),
			YearRecapShareEnabled:    envBool("YEAR_RECAP_SHARE_ENABLED", false),
			YearRecapTelegramEnabled: envBool("YEAR_RECAP_TELEGRAM_ENABLED", false),
		},
		ReactionMedia: ReactionMedia{
			PublicBaseURL:         os.Getenv("REACTION_MEDIA_PUBLIC_BASE_URL"),
			RustfsInternalBaseURL: os.Getenv("RUSTFS_INTERNAL_BASE_URL"),
			RustfsBucket:          envOr("RUSTFS_BUCKET", "filmony-reactions"),
			RustfsAccessKey:       os.Getenv("RUSTFS_ACCESS_KEY"),
			RustfsSecretKey:       os.Getenv("RUSTFS_SECRET_KEY"),
		},
		Kinopoisk: Kinopoisk{
			APIKey:  os.Getenv("KINOPOISK_API_KEY"),
			BaseURL: os.Getenv("KINOPOISK_API_BASE_URL"),
		},
		Rawg: Rawg{
			APIKey:  os.Getenv("RAWG_API_KEY"),
			BaseURL: envOr("RAWG_API_BASE_URL", "https://api.rawg.io/api"),
		},
		TelegramBotToken:       envOr("TELEGRAM_BOT_TOKEN", os.Getenv("TG_APP_TOKEN")),
		TelegramBotUsername:    os.Getenv("TELEGRAM_BOT_USERNAME"),
		SentryDSN:              os.Getenv("SENTRY_DSN"),
		SentryRelease:          os.Getenv("SENTRY_RELEASE"),
		SentryTracesSampleRate: envFloat("SENTRY_TRACES_SAMPLE_RATE", 0),
		FrontendSentryDSN:      os.Getenv("FRONTEND_SENTRY_DSN"),
		CORSAllowOrigins:       parseCORSAllowOrigins(os.Getenv("CORS_ALLOW_ORIGINS")),
		CORSAllowCredentials:   envBool("CORS_ALLOW_CREDENTIALS", true),
	}
	if port := os.Getenv("PORT"); port != "" && os.Getenv("HTTP_ADDR") == "" {
		cfg.HTTPAddr = fmt.Sprintf(":%s", port)
	}
	return cfg, nil
}

func envBool(key string, fallback bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return b
}

func parseCORSAllowOrigins(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{
			"http://localhost:5173",
			"http://localhost:5176",
			"http://127.0.0.1:5173",
			"http://127.0.0.1:5176",
			"https://filmony.admin-garbata.lol",
		}
	}
	if strings.HasPrefix(raw, "[") {
		raw = strings.TrimPrefix(raw, "[")
		raw = strings.TrimSuffix(raw, "]")
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, `"'`)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt64(key string, fallback int64) int64 {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func envFloat(key string, fallback float64) float64 {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return f
}

// ParseIntEnv returns an int from env or default; invalid values return an error.
func ParseIntEnv(key string, def int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return n, nil
}
