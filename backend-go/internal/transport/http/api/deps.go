package api

import (
	"log/slog"

	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
)

// Deps wires HTTP handlers to platform services.
type Deps struct {
	Logger   *slog.Logger
	DB       *postgres.Pool
	Redis    *platformredis.Client
	Auth     auth.MiddlewareConfig
	IsProd   bool
	Flags    config.FeatureFlags
	Reaction config.ReactionMedia
}