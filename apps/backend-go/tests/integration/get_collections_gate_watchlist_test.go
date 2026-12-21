//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestCollectionsListAndDetail(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 97001)
	filmID := support.SeedFilm(t, h.Pool, 770001, "Collection Film", []string{"драма"}, 77001, "Dir")
	support.SeedCollection(t, h.Pool, "go-test-coll", "curated", "Go Test Collection", []int{filmID})

	resp := h.GET(t, "/api/collections", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status %d", resp.StatusCode)
	}
	var list struct {
		Items []struct {
			Slug string `json:"slug"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &list)
	if len(list.Items) < 1 {
		t.Fatal("expected collections")
	}

	resp = h.GET(t, "/api/collections/go-test-coll", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("detail status %d", resp.StatusCode)
	}
	var summary struct {
		Slug           string `json:"slug"`
		ViewerProgress *struct {
			TotalCount int `json:"total_count"`
		} `json:"viewer_progress"`
	}
	decodeJSON(t, resp.Body, &summary)
	if summary.Slug != "go-test-coll" || summary.ViewerProgress == nil {
		t.Fatalf("bad summary %+v", summary)
	}

	resp = h.GET(t, "/api/collections/missing-slug", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404 got %d", resp.StatusCode)
	}
}

func TestCollectionFilmsPage(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 97002)
	filmID := support.SeedFilm(t, h.Pool, 770002, "In Collection", []string{"драма"}, 77002, "Dir")
	support.SeedCollection(t, h.Pool, "go-films-coll", "curated", "Films Coll", []int{filmID})
	support.SeedUserCardRating(t, h.Pool, userID, filmID, 770002, 7.0)

	resp := h.GET(t, "/api/collections/go-films-coll/films?limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var page struct {
		Items []struct {
			FilmID         int   `json:"film_id"`
			ViewerHasRated *bool `json:"viewer_has_rated"`
		} `json:"items"`
		TotalCount int `json:"total_count"`
	}
	decodeJSON(t, resp.Body, &page)
	if page.TotalCount != 1 || len(page.Items) != 1 {
		t.Fatalf("bad page %+v", page)
	}
	if page.Items[0].FilmID != filmID || page.Items[0].ViewerHasRated == nil || !*page.Items[0].ViewerHasRated {
		t.Fatalf("expected viewer rated %+v", page.Items[0])
	}

	resp = h.GET(t, "/api/collections/go-films-coll/films?cursor=bad", tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("want 422 got %d", resp.StatusCode)
	}
}

func TestCollectionDirectorListAndFilmRatingFields(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 97006)
	otherID, _ := h.InsertUser(t, 97007)
	ratedFilmID := support.SeedFilm(t, h.Pool, 770006, "Director Coll Rated", []string{"драма"}, 77006, "Nolan")
	unratedFilmID := support.SeedFilm(t, h.Pool, 770007, "Director Coll Unrated", []string{"драма"}, 77007, "Nolan")
	cover := "https://cdn.example/director-cover.jpg"
	dirKp := 50001
	support.SeedCollectionWithCover(t, h.Pool, "go-director-coll", "director", "Nolan Picks", []int{ratedFilmID, unratedFilmID}, &cover, &dirKp)
	support.SeedUserCardRating(t, h.Pool, userID, ratedFilmID, 770006, 7.0)
	support.SeedUserCardRating(t, h.Pool, otherID, ratedFilmID, 770006, 9.0)

	resp := h.GET(t, "/api/collections?kind=director", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status %d", resp.StatusCode)
	}
	var list struct {
		Items []struct {
			Slug      string  `json:"slug"`
			CoverURL  *string `json:"cover_url"`
			DirectorK *int    `json:"director_kinopoisk_id"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &list)
	var found bool
	for _, it := range list.Items {
		if it.Slug != "go-director-coll" {
			continue
		}
		found = true
		if it.CoverURL == nil || *it.CoverURL != cover {
			t.Fatalf("cover_url want %q got %#v", cover, it.CoverURL)
		}
		if it.DirectorK == nil || *it.DirectorK != dirKp {
			t.Fatalf("director_kinopoisk_id want %d got %#v", dirKp, it.DirectorK)
		}
	}
	if !found {
		t.Fatal("director collection not in list")
	}

	resp = h.GET(t, "/api/collections/go-director-coll/films?limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("films status %d", resp.StatusCode)
	}
	var page struct {
		Items []struct {
			FilmID             int      `json:"film_id"`
			ViewerRating       *float64 `json:"viewer_rating"`
			CommunityAvgRating *float64 `json:"community_avg_rating"`
			RatingsCount       int      `json:"ratings_count"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &page)
	if len(page.Items) != 2 {
		t.Fatalf("want 2 films got %+v", page)
	}
	byFilm := map[int]struct {
		ViewerRating       *float64
		CommunityAvgRating *float64
		RatingsCount       int
	}{}
	for _, it := range page.Items {
		byFilm[it.FilmID] = struct {
			ViewerRating       *float64
			CommunityAvgRating *float64
			RatingsCount       int
		}{it.ViewerRating, it.CommunityAvgRating, it.RatingsCount}
	}
	rated := byFilm[ratedFilmID]
	if rated.ViewerRating == nil || *rated.ViewerRating != 7.0 {
		t.Fatalf("viewer_rating want 7.0 got %#v", rated.ViewerRating)
	}
	if rated.CommunityAvgRating == nil || *rated.CommunityAvgRating != 8.0 {
		t.Fatalf("community_avg_rating want 8.0 got %#v", rated.CommunityAvgRating)
	}
	if rated.RatingsCount != 2 {
		t.Fatalf("ratings_count want 2 got %d", rated.RatingsCount)
	}
	unrated := byFilm[unratedFilmID]
	if unrated.ViewerRating != nil {
		t.Fatalf("viewer_rating want nil got %#v", unrated.ViewerRating)
	}
	if unrated.CommunityAvgRating != nil {
		t.Fatalf("community_avg_rating want nil got %#v", unrated.CommunityAvgRating)
	}
	if unrated.RatingsCount != 0 {
		t.Fatalf("ratings_count want 0 got %d", unrated.RatingsCount)
	}
}

func TestGateStatus(t *testing.T) {
	h := support.New(t)
	gateID, tok := support.InsertGateRequest(t, h.Pool, h.Secret, 88050)

	resp := h.GET(t, "/api/gate/status", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		GateRequestID  string `json:"gate_request_id"`
		TelegramUserID int64  `json:"telegram_user_id"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.GateRequestID != gateID.String() || body.TelegramUserID != 88050 {
		t.Fatalf("bad body %+v", body)
	}
}

func TestWatchlistPresenceAndPlannedCard(t *testing.T) {
	h := support.New(t)
	userID, tok := h.InsertUser(t, 97003)
	filmID := support.SeedFilm(t, h.Pool, 770003, "Later Film", []string{"драма"}, 77003, "Dir")
	cardID := fmt.Sprintf("kp:%d", 770003)
	support.SeedWatchlistEntry(t, h.Pool, userID, cardID)
	support.SeedPlannedFilmCard(t, h.Pool, userID, filmID, 770003, "weekend")

	resp := h.GET(t, fmt.Sprintf("/api/me/watchlist/presence?card_id=%s", cardID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("presence status %d", resp.StatusCode)
	}
	var membership struct {
		InWatchlist bool `json:"in_watchlist"`
	}
	decodeJSON(t, resp.Body, &membership)
	if !membership.InWatchlist {
		t.Fatal("expected in watchlist")
	}

	resp = h.GET(t, fmt.Sprintf("/api/me/watchlist/films/%d", filmID), tok)
	decodeJSON(t, resp.Body, &membership)
	if !membership.InWatchlist {
		t.Fatal("expected film in watchlist")
	}

	resp = h.GET(t, fmt.Sprintf("/api/me/planned-card?film_id=%d", filmID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("planned status %d", resp.StatusCode)
	}
	var planned struct {
		WatchNote string `json:"watch_note"`
	}
	decodeJSON(t, resp.Body, &planned)
	if planned.WatchNote != "weekend" {
		t.Fatalf("bad planned %+v", planned)
	}
}

func TestWatchlistOverlapsAndEveningForTwo(t *testing.T) {
	h := support.New(t)
	actorID, actorTok := h.InsertUser(t, 97004)
	partnerID, _ := h.InsertUser(t, 97005)
	filmID := support.SeedFilm(t, h.Pool, 770004, "Shared Later", []string{"драма"}, 77004, "Dir")
	cardID := fmt.Sprintf("kp:%d", 770004)
	support.SeedWatchlistEntry(t, h.Pool, actorID, cardID)
	support.SeedWatchlistEntry(t, h.Pool, partnerID, cardID)

	resp := h.GET(t, "/api/me/watchlist/overlaps", actorTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("overlaps status %d", resp.StatusCode)
	}
	var overlaps struct {
		Items []struct {
			FilmID   *int `json:"film_id"`
			Partners []struct {
				UserID string `json:"user_id"`
			} `json:"partners"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &overlaps)
	if len(overlaps.Items) < 1 {
		t.Fatal("expected overlap")
	}

	resp = h.GET(t, fmt.Sprintf("/api/me/watchlist/evening-for-two?partner_user_id=%s", partnerID), actorTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("evening status %d", resp.StatusCode)
	}
	var pick struct {
		FilmID int `json:"film_id"`
	}
	decodeJSON(t, resp.Body, &pick)
	if pick.FilmID != filmID {
		t.Fatalf("bad pick %+v", pick)
	}
}
