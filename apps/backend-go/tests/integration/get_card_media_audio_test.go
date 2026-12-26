//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestCardMediaAudioProxyNewAndLegacyKeys(t *testing.T) {
	const newKey = "user_media/movie_card_audio/test-new.mp3"
	const legacyKey = "card-audio/legacy-user/clip.mp3"

	h := support.New(t,
		support.WithReactionGetter(s3.StaticGetter{Fn: func(_ context.Context, key string) (s3.ObjectResult, error) {
			switch key {
			case newKey:
				return s3.ObjectResult{Body: []byte("new-audio"), ContentType: "audio/mpeg"}, nil
			case legacyKey:
				return s3.ObjectResult{Body: []byte("legacy-audio"), ContentType: "audio/mpeg"}, nil
			default:
				return s3.ObjectResult{}, fmt.Errorf("unexpected key %q", key)
			}
		}}),
	)

	for _, tc := range []struct {
		name     string
		path     string
		wantBody string
	}{
		{"new prefix", "/api/cards/media/" + newKey, "new-audio"},
		{"legacy prefix", "/api/cards/media/" + legacyKey, "legacy-audio"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := h.GET(t, tc.path, "")
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status %d", resp.StatusCode)
			}
			if resp.Header.Get("Content-Type") != "audio/mpeg" {
				t.Fatalf("content-type %q", resp.Header.Get("Content-Type"))
			}
			body, _ := io.ReadAll(resp.Body)
			if string(body) != tc.wantBody {
				t.Fatalf("body %q", body)
			}
		})
	}
}

func TestCardMediaAudioProxyRejectsUnsafeKey(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/cards/media/evil/../secret.mp3", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
