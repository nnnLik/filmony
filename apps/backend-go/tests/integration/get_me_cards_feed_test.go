//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMeProfileBootstrapAndTags(t *testing.T) {
	h := support.New(t)
	ownerID, tok := h.InsertUser(t, 99101)
	filmID := support.SeedFilm(t, h.Pool, 99101001, "Bootstrap Film", []string{"драма"}, 99101001, "Dir")
	cardID := support.SeedUserCardRating(t, h.Pool, ownerID, filmID, 99101001, 7.5)
	_, err := h.Pool.Exec(context.Background(), `UPDATE user_card SET completed_at = $2 WHERE id = $1`, cardID, time.Now().UTC())
	if err != nil {
		t.Fatalf("completed_at: %v", err)
	}

	resp := h.GET(t, "/api/me/profile", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("profile %d", resp.StatusCode)
	}
	var profile struct {
		ID          string `json:"id"`
		ProfileSlug string `json:"profile_slug"`
		CardsCount  int    `json:"cards_count"`
	}
	decodeJSON(t, resp.Body, &profile)
	if profile.ID != ownerID.String() || profile.CardsCount < 1 {
		t.Fatalf("profile %+v", profile)
	}

	resp = h.GET(t, "/api/me/card-categories", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("categories %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/me/movie-card-tags", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("tags %d", resp.StatusCode)
	}

	resp = h.GET(t, "/api/me/bootstrap?feed_limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bootstrap %d", resp.StatusCode)
	}
	var boot struct {
		Profile map[string]any `json:"profile"`
	}
	decodeJSON(t, resp.Body, &boot)
	if boot.Profile["id"] != ownerID.String() {
		t.Fatalf("bootstrap profile missing")
	}
}

func TestCardsFeedDetailCommentsGlobal(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 99201)
	viewerID, viewerTok := h.InsertUser(t, 99202)
	filmID := support.SeedFilm(t, h.Pool, 99201001, "Feed Film", []string{"комедия"}, 99201001, "Dir A")
	cardID := support.SeedUserCardRating(t, h.Pool, ownerID, filmID, 99201001, 9.0)
	_, err := h.Pool.Exec(context.Background(), `UPDATE user_card SET completed_at = $2 WHERE id = $1`, cardID, time.Now().UTC())
	if err != nil {
		t.Fatalf("completed_at: %v", err)
	}
	var commentID int
	err = h.Pool.QueryRow(context.Background(), `
INSERT INTO card_comment (card_id, user_id, text) VALUES ($1, $2, 'hello')
RETURNING id`, cardID, ownerID).Scan(&commentID)
	if err != nil {
		t.Fatalf("comment: %v", err)
	}
	support.SeedReactionCatalog(t, h.Pool)
	var reactionTypeID int
	err = h.Pool.QueryRow(context.Background(), `SELECT id FROM reaction_type ORDER BY id LIMIT 1`).Scan(&reactionTypeID)
	if err != nil {
		t.Fatalf("reaction type: %v", err)
	}
	_, err = h.Pool.Exec(context.Background(), `
INSERT INTO user_reaction (user_id, reaction_type_id, target_kind, target_id)
VALUES ($1, $2, 'movie_card', $3)`, ownerID, reactionTypeID, cardID)
	if err != nil {
		t.Fatalf("card user_reaction: %v", err)
	}
	_, err = h.Pool.Exec(context.Background(), `
INSERT INTO user_reaction (user_id, reaction_type_id, target_kind, target_id)
VALUES ($1, $2, 'movie_card_comment', $3)`, viewerID, reactionTypeID, commentID)
	if err != nil {
		t.Fatalf("user_reaction: %v", err)
	}

	resp := h.GET(t, fmt.Sprintf("/api/cards/%d", cardID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("card detail %d", resp.StatusCode)
	}
	var detail struct {
		ID        int    `json:"id"`
		FilmTitle string `json:"film_title"`
		Reactions struct {
			Counts []struct {
				Count int `json:"count"`
			} `json:"counts"`
		} `json:"reactions"`
	}
	decodeJSON(t, resp.Body, &detail)
	if detail.ID != cardID || detail.FilmTitle == "" {
		t.Fatalf("detail %+v", detail)
	}
	if len(detail.Reactions.Counts) != 1 || detail.Reactions.Counts[0].Count != 1 {
		t.Fatalf("card reactions %+v", detail.Reactions)
	}

	resp = h.GET(t, fmt.Sprintf("/api/cards/%d/comments", cardID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("comments %d", resp.StatusCode)
	}
	var comments struct {
		Items []struct {
			ID        int `json:"id"`
			Reactions struct {
				Counts []struct {
					Count int `json:"count"`
				} `json:"counts"`
			} `json:"reactions"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &comments)
	if len(comments.Items) != 1 || comments.Items[0].ID != commentID {
		t.Fatalf("comments items %+v", comments.Items)
	}
	if len(comments.Items[0].Reactions.Counts) != 1 || comments.Items[0].Reactions.Counts[0].Count != 1 {
		t.Fatalf("comment reactions %+v", comments.Items[0].Reactions)
	}
	resp = h.GET(t, fmt.Sprintf("/api/cards/%d/following-ratings", cardID), viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("following-ratings %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/cards/feed?limit=5", viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cards feed %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/cards/watched-inline-picker?q=Feed", ownerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("picker %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/feed/global?limit=5", viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("global feed %d", resp.StatusCode)
	}
	resp = h.GET(t, "/api/feed/global?limit=5&kind=not_seen", viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("global feed not_seen %d", resp.StatusCode)
	}
}

func TestGateAccessRequestsDeveloperOnly(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99301)
	resp := h.GET(t, "/api/me/gate-access-requests", tok)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("want 403 got %d", resp.StatusCode)
	}
	devID, devTok := h.InsertUser(t, 475835202)
	_ = devID
	support.InsertGateRequest(t, h.Pool, h.Secret, 99301999)
	resp = h.GET(t, "/api/me/gate-access-requests", devTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("gate list %d", resp.StatusCode)
	}
}
