package api

import (
	"log/slog"
	"net/http"

	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/kinopoisk"
	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
	platforms3 "github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

// Deps wires HTTP handlers to platform services.
type Deps struct {
	Logger              *slog.Logger
	DB                  *postgres.Pool
	Redis               *platformredis.Client
	Auth                auth.MiddlewareConfig
	IsProd              bool
	Flags               config.FeatureFlags
	Reaction            config.ReactionMedia
	ReactionGetter      platforms3.Getter
	reactionClient      *platforms3.ReactionClient
	Kinopoisk           *kinopoisk.Client
	RAWG                *rawg.Client
	TelegramBotToken    string
	TelegramBotUsername string
	TelegramAPIBase     string
	FeedHead            *globalhead.Broker
	Jobs                *jobs.Enqueuer
	CORSAllowOrigins    []string
	FrontendSentryDSN   string
	PosterHTTPClient    *http.Client
}

func (d *Deps) frontendSentryIngestURL() (string, bool) {
	return sentryIngestEnvelopeURL(d.FrontendSentryDSN)
}

// MediaClient is the configured RustFS client, if any.
func (d *Deps) MediaClient() *platforms3.ReactionClient {
	return d.reactionClient
}

// InitReactionStore builds the RustFS client from Reaction settings unless ReactionGetter is set.
func (d *Deps) InitReactionStore() error {
	reactions.ConfigureMedia(d.Reaction.PublicBaseURL, d.Reaction.RustfsInternalBaseURL)
	if d.ReactionGetter != nil {
		return nil
	}
	cl, err := platforms3.NewReactionClientFromConfig(d.Reaction)
	if err != nil {
		return err
	}
	d.reactionClient = cl
	return nil
}
