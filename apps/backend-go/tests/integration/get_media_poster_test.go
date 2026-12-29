package integration_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/transport/http/api"
)

type posterRoundTripFunc func(*http.Request) (*http.Response, error)

func (f posterRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGetMediaPoster(t *testing.T) {
	deps := &api.Deps{
		Logger:   slog.Default(),
		FeedHead: globalhead.New(nil),
		PosterHTTPClient: &http.Client{
			Transport: posterRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("poster")),
					Header:     http.Header{"Content-Type": []string{"image/jpeg"}},
				}, nil
			}),
		},
	}
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		api.Mount(r, deps)
	})

	t.Run("disallowed host 400", func(t *testing.T) {
		path := "/api/media/poster?src=" + url.QueryEscape("https://evil.example/p.jpg")
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("allowed host 200", func(t *testing.T) {
		src := "https://kinopoiskapiunofficial.tech/images/posters/kp/6034.jpg"
		path := "/api/media/poster?src=" + url.QueryEscape(src)
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Content-Type"); got != "image/jpeg" {
			t.Fatalf("content-type %q", got)
		}
		if rec.Body.String() != "poster" {
			t.Fatalf("body %q", rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age") {
			t.Fatalf("cache-control %q", cc)
		}
	})
}
