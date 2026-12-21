package developer

import (
	"context"
	"crypto/subtle"
	"errors"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/user"
)

// Python const.developers.DEVELOPER_TELEGRAM_USER_IDS
var telegramAllowlist = []int64{475835202}

// IsDeveloperTelegramID constant-time check like Python is_developer_telegram_id.
func IsDeveloperTelegramID(telegramUserID int64) bool {
	candidate := []byte(strconv.FormatInt(telegramUserID, 10))
	for _, allowed := range telegramAllowlist {
		if subtle.ConstantTimeCompare(candidate, []byte(strconv.FormatInt(allowed, 10))) == 1 {
			return true
		}
	}
	return false
}

// ModeState for GET /api/me/developer-mode.
type ModeState struct {
	IsDeveloper bool `json:"is_developer"`
	Enabled     bool `json:"enabled"`
}

func GetDeveloperMode(ctx context.Context, pool *pgxpool.Pool, profile user.Profile) (ModeState, error) {
	if !IsDeveloperTelegramID(profile.TelegramUserID) {
		return ModeState{IsDeveloper: false, Enabled: false}, nil
	}
	enabled, err := loadDeveloperModeEnabled(ctx, pool, profile.ID)
	if err != nil {
		return ModeState{}, err
	}
	return ModeState{IsDeveloper: true, Enabled: enabled}, nil
}

func loadDeveloperModeEnabled(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (bool, error) {
	raw, err := db.New(pool).GetUserDeveloperModeEnabled(ctx, pgconv.UUID(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return raw, nil
}

// FeatureFlagsResponse for GET /api/me/feature-flags.
type FeatureFlagsResponse struct {
	Flags         map[string]bool `json:"flags"`
	DeveloperMode bool            `json:"developer_mode"`
}

func ResolveFeatureFlags(ctx context.Context, pool *pgxpool.Pool, profile user.Profile, cfg config.FeatureFlags) (FeatureFlagsResponse, error) {
	flags := map[string]bool{
		"year_recap_enabled":          cfg.YearRecapEnabled,
		"year_recap_public_enabled":   cfg.YearRecapPublicEnabled,
		"year_recap_music_enabled":    cfg.YearRecapMusicEnabled,
		"year_recap_details_enabled":  cfg.YearRecapDetailsEnabled,
		"year_recap_share_enabled":    cfg.YearRecapShareEnabled,
		"year_recap_telegram_enabled": cfg.YearRecapTelegramEnabled,
	}
	devMode := false
	if IsDeveloperTelegramID(profile.TelegramUserID) {
		enabled, _ := loadDeveloperModeEnabled(ctx, pool, profile.ID)
		devMode = enabled
		if enabled {
			for k := range flags {
				flags[k] = true
			}
		}
	}
	return FeatureFlagsResponse{Flags: flags, DeveloperMode: devMode}, nil
}
