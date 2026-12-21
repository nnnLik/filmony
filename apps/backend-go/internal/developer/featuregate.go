package developer

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/user"
)

// YearRecapEnabledForViewer mirrors Python require_feature(YEAR_RECAP_ENABLED) bypass.
func YearRecapEnabledForViewer(ctx context.Context, pool *pgxpool.Pool, profile *user.Profile, cfg config.FeatureFlags) bool {
	return featureEnabled(ctx, pool, profile, cfg.YearRecapEnabled)
}

// YearRecapPublicEnabledForViewer mirrors ResolveFeatureFlags YEAR_RECAP_PUBLIC_ENABLED.
func YearRecapPublicEnabledForViewer(ctx context.Context, pool *pgxpool.Pool, profile *user.Profile, cfg config.FeatureFlags) bool {
	return featureEnabled(ctx, pool, profile, cfg.YearRecapPublicEnabled)
}

// YearRecapMusicEnabled mirrors YEAR_RECAP_MUSIC_ENABLED.
func YearRecapMusicEnabled(ctx context.Context, pool *pgxpool.Pool, profile *user.Profile, cfg config.FeatureFlags) bool {
	return featureEnabled(ctx, pool, profile, cfg.YearRecapMusicEnabled)
}

func featureEnabled(ctx context.Context, pool *pgxpool.Pool, profile *user.Profile, global bool) bool {
	if global {
		return true
	}
	if profile == nil || pool == nil {
		return false
	}
	if !IsDeveloperTelegramID(profile.TelegramUserID) {
		return false
	}
	enabled, err := loadDeveloperModeEnabled(ctx, pool, profile.ID)
	return err == nil && enabled
}

// DeveloperPreviewEnabled is developer mode on for previewing hidden recaps.
func DeveloperPreviewEnabled(ctx context.Context, pool *pgxpool.Pool, profile *user.Profile) bool {
	if profile == nil || pool == nil {
		return false
	}
	if !IsDeveloperTelegramID(profile.TelegramUserID) {
		return false
	}
	enabled, err := loadDeveloperModeEnabled(ctx, pool, profile.ID)
	return err == nil && enabled
}

// OptionalProfileFromRequest loads user profile when viewer is authenticated.
func OptionalProfileFromRequest(ctx context.Context, pool *pgxpool.Pool, userID *uuid.UUID) (*user.Profile, error) {
	if userID == nil {
		return nil, nil
	}
	p, err := user.GetByID(ctx, db.New(pool), *userID)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
