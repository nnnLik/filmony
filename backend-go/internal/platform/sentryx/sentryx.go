package sentryx

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
)

// Options configures the Sentry SDK for a filmony process.
type Options struct {
	DSN                string
	Environment        string
	Release            string
	IsProduction       bool
	TracesSampleRate   float64
	TelegramBotToken   string
}

var telegramTokenPath = regexp.MustCompile(`bot[^/]+/`)

// Init enables Sentry when DSN is non-empty. Returns whether the SDK is active.
func Init(opts Options) (bool, error) {
	if strings.TrimSpace(opts.DSN) == "" {
		return false, nil
	}

	sampleRate := opts.TracesSampleRate
	if sampleRate <= 0 {
		if opts.IsProduction {
			sampleRate = 0.1
		} else {
			sampleRate = 1.0
		}
	}

	clientOpts := sentry.ClientOptions{
		Dsn:              opts.DSN,
		Environment:      opts.Environment,
		Release:          opts.Release,
		EnableTracing:    true,
		TracesSampleRate: sampleRate,
		// Prefer DataCollection over deprecated SendDefaultPII=false.
		DataCollection: &sentry.DataCollection{
			UserInfo:   sentry.Set(false),
			HTTPBodies: []sentry.BodyType{},
			Cookies:    &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff},
			HTTPHeaders: &sentry.HeaderCollectionConfig{
				Request:  &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionDenyList},
				Response: &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionDenyList},
			},
			QueryParams: &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionDenyList},
		},
		BeforeSend: scrubBeforeSend(opts.TelegramBotToken),
	}
	if err := sentry.Init(clientOpts); err != nil {
		return false, fmt.Errorf("sentry.Init: %w", err)
	}
	return true, nil
}

// Flush waits for buffered events before process exit.
func Flush() {
	sentry.Flush(2 * time.Second)
}

// CapturePanic reports a recovered panic value to Sentry.
func CapturePanic(recovered any) {
	if recovered == nil {
		return
	}
	sentry.CurrentHub().Recover(recovered)
}

func scrubBeforeSend(botToken string) func(*sentry.Event, *sentry.EventHint) *sentry.Event {
	return func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
		if event == nil {
			return nil
		}
		event.Message = scrubText(event.Message, botToken)
		for i := range event.Exception {
			event.Exception[i].Value = scrubText(event.Exception[i].Value, botToken)
		}
		for i := range event.Breadcrumbs {
			if event.Breadcrumbs[i].Message != "" {
				event.Breadcrumbs[i].Message = scrubText(event.Breadcrumbs[i].Message, botToken)
			}
		}
		return event
	}
}

func scrubText(s, botToken string) string {
	if s == "" {
		return s
	}
	out := s
	if botToken != "" {
		out = strings.ReplaceAll(out, botToken, "[REDACTED_TELEGRAM_TOKEN]")
	}
	out = telegramTokenPath.ReplaceAllString(out, "bot[REDACTED]/")
	return out
}