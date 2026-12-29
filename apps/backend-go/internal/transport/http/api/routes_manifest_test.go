package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"log/slog"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/transport/http/api"
)

var nativeGETPaths = []string{
	"/api/hello",
	"/api/me",
	"/api/me/profile",
	"/api/me/bootstrap",
	"/api/me/card-categories",
	"/api/me/movie-card-tags",
	"/api/me/gate-access-requests",
	"/api/me/streak",
	"/api/profile/streak",
	"/api/me/developer-mode",
	"/api/me/taste-duel",
	"/api/profile/duel/00000000-0000-0000-0000-000000000001",
	"/api/me/feature-flags",
	"/api/me/recap/latest",
	"/api/me/recap/2025/11",
	"/api/me/digest/month/latest",
	"/api/me/digest/month/2025/11",
	"/api/reactions/asset/reactions/pepe/9137-gasp.png",
	"/api/reactions/catalog",
	"/api/reactions/actors",
	"/api/me/achievements",
	"/api/me/gamification",
	"/api/users/00000000-0000-0000-0000-000000000001/achievements/compare",
	"/api/users/00000000-0000-0000-0000-000000000001/gamification/passport",
	"/api/users/00000000-0000-0000-0000-000000000001/rated-directors",
	"/api/users/00000000-0000-0000-0000-000000000001/rated-franchises",
	"/api/users/avatar-media/user_media/avatars/00000000-0000-0000-0000-000000000001",
	"/api/users/00000000-0000-0000-0000-000000000001/telegram-avatar",
	"/api/users/00000000-0000-0000-0000-000000000001/movie-card-tags",
	"/api/users/00000000-0000-0000-0000-000000000001/card-categories",
	"/api/users/00000000-0000-0000-0000-000000000001/cards",
	"/api/users/00000000-0000-0000-0000-000000000001/watchlist",
	"/api/users/00000000-0000-0000-0000-000000000001/feed-posts",
	"/api/users/00000000-0000-0000-0000-000000000001/activity-heatmap",
	"/api/users/00000000-0000-0000-0000-000000000001/stats",
	"/api/users/00000000-0000-0000-0000-000000000001/subscriptions",
	"/api/users/00000000-0000-0000-0000-000000000001",
	"/api/search",
	"/api/search/members",
	"/api/search/suggestions",
	"/api/genres",
	"/api/directors",
	"/api/actors/1",
	"/api/franchises/kp_franchise:1",
	"/api/recommendations/mood?mood=laugh&limit=10",
	"/api/catalog/films",
	"/api/catalog/search?provider=kinopoisk&q=abc",
	"/api/catalog/candidates?q=abc",
	"/api/catalog/items/1",
	"/api/catalog/items/1/community-cards",
	"/api/catalog/items/1/following-ratings",
	"/api/films/1",
	"/api/films/1/community-cards",
	"/api/films/1/following-ratings",
	"/api/films/1/collections",
	"/api/collections",
	"/api/collections/test-slug",
	"/api/collections/test-slug/films",
	"/api/collections/test-slug/next-film",
	"/api/collections/test-slug/next-films",
	"/api/gate/status",
	"/api/me/planned-card?film_id=1",
	"/api/me/watchlist/overlaps",
	"/api/me/watchlist/evening-for-two?partner_user_id=00000000-0000-0000-0000-000000000001",
	"/api/me/watchlist/presence?card_id=kp:1",
	"/api/me/watchlist/films/1",
	"/api/cards/feed",
	"/api/cards/watched-inline-picker",
	"/api/cards/media/user_media/movie_card_audio/x",
	"/api/cards/1/following-ratings",
	"/api/cards/1/comments",
	"/api/cards/1/comments/1/replies",
	"/api/cards/1",
	"/api/feed/global",
	"/api/feed/global/events",
	"/api/me/year-recap/banners",
	"/api/me/year-recap/latest",
	"/api/me/year-recap/2026",
	"/api/year-recap/music/738499.mp3",
	"/api/feed-posts/1",
	"/api/feed-posts/1/comments",
	"/api/feed-posts/1/comments/1/replies",
	"/api/media-news/1",
	"/api/media-news/1/comments",
	"/api/media-news/1/comments/1/replies",
	"/api/media/poster?src=https%3A%2F%2Fkinopoiskapiunofficial.tech%2Fimages%2Fposters%2Fkp%2F6034.jpg",
	"/api/feed-posts/media/user_media/feed_posts/x/x.webp",
	"/api/users/00000000-0000-0000-0000-000000000001/year-recap/latest",
	"/api/users/00000000-0000-0000-0000-000000000001/year-recap/2026",
	"/api/users/00000000-0000-0000-0000-000000000001/recap/latest",
	"/api/users/00000000-0000-0000-0000-000000000001/recap/2025/11",
}

func TestNativeGETRoutesNot501(t *testing.T) {
	deps := &api.Deps{Logger: slog.Default(), FeedHead: globalhead.New(nil)}
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		api.Mount(r, deps)
	})

	for _, path := range nativeGETPaths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code == http.StatusNotImplemented {
			t.Errorf("GET %s: should be registered natively, got 501", path)
		}
	}
}

func TestRemovedRoutes404(t *testing.T) {
	deps := &api.Deps{Logger: slog.Default(), FeedHead: globalhead.New(nil)}
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		api.Mount(r, deps)
	})
	for _, path := range []string{"/api/watch-parties/x", "/api/films/1/playback"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: want 404, got %d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "not_found") {
			t.Errorf("GET %s: want not_found detail", path)
		}
	}
}
