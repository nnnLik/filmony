//go:build integration

package integration_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestReactionAssetInvalidKey404(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/reactions/asset/reactions/pepe", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestReactionAsset503WhenProxyDisabled(t *testing.T) {
	h := support.New(t, support.WithReactionMedia(config.ReactionMedia{}))
	resp := h.GET(t, "/api/reactions/asset/reactions/pepe/9137-gasp.png", "")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestReactionAssetReturnsBytesFromGetter(t *testing.T) {
	h := support.New(t,
		support.WithReactionMedia(config.ReactionMedia{
			RustfsInternalBaseURL: "http://rustfs:9000",
			RustfsBucket:          "filmony-reactions",
			RustfsAccessKey:       "x",
			RustfsSecretKey:       "y",
		}),
		support.WithReactionGetter(s3.StaticGetter{Fn: func(_ context.Context, key string) (s3.ObjectResult, error) {
			if key != "reactions/pepe/9137-gasp.png" {
				return s3.ObjectResult{}, s3.ErrNotFound
			}
			return s3.ObjectResult{Body: []byte("\x89PNG\r\n\x1a\n"), ContentType: "image/png"}, nil
		}}),
	)
	resp := h.GET(t, "/api/reactions/asset/reactions/pepe/9137-gasp.png", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("content-type %q", resp.Header.Get("Content-Type"))
	}
	body, _ := io.ReadAll(resp.Body)
	if len(body) < 4 || string(body[:4]) != "\x89PNG" {
		t.Fatalf("body %q", body)
	}
}

func TestReactionAsset404WhenObjectMissing(t *testing.T) {
	h := support.New(t,
		support.WithReactionMedia(config.ReactionMedia{RustfsInternalBaseURL: "http://rustfs:9000"}),
		support.WithReactionGetter(s3.StaticGetter{Fn: func(context.Context, string) (s3.ObjectResult, error) {
			return s3.ObjectResult{}, s3.ErrNotFound
		}}),
	)
	resp := h.GET(t, "/api/reactions/asset/reactions/pepe/missing.png", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
