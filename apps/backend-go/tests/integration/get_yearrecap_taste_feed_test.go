//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
	"github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/internal/yearrecap"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestYearRecapDisabledReturns404(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 99101)
	resp := h.GET(t, "/api/me/year-recap/2026", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestYearRecapReadSeededSnapshot(t *testing.T) {
	flags := config.FeatureFlags{YearRecapEnabled: true}
	h := support.New(t, support.WithFeatureFlags(flags))
	uid, tok := h.InsertUser(t, 99102)
	support.SeedRatedCards(t, h.Pool, uid, 10, 99102000)
	support.SeedYearRecapSnapshot(t, h.Pool, uid, 2026, false)

	resp := h.GET(t, "/api/me/year-recap/2026", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Year    int `json:"year"`
		Payload struct {
			Archetype struct {
				Title string `json:"title"`
			} `json:"archetype"`
		} `json:"payload"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.Year != 2026 || body.Payload.Archetype.Title != "Test Archetype" {
		t.Fatalf("bad body %+v", body)
	}
}

func TestYearRecapMusicProxy(t *testing.T) {
	flags := config.FeatureFlags{YearRecapMusicEnabled: true}
	h := support.New(t,
		support.WithFeatureFlags(flags),
		support.WithReactionMedia(config.ReactionMedia{
			RustfsInternalBaseURL: "http://rustfs:9000",
			RustfsBucket:          "filmony-reactions",
			RustfsAccessKey:       "x",
			RustfsSecretKey:       "y",
		}),
		support.WithReactionGetter(s3.StaticGetter{Fn: func(_ context.Context, key string) (s3.ObjectResult, error) {
			want, _ := yearrecap.MusicAssetKey(738499)
			if key != want {
				return s3.ObjectResult{}, s3.ErrNotFound
			}
			return s3.ObjectResult{Body: []byte("ID3"), ContentType: "audio/mpeg"}, nil
		}}),
	)
	resp := h.GET(t, "/api/year-recap/music/738499.mp3", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "audio/mpeg" {
		t.Fatalf("content-type %q", resp.Header.Get("Content-Type"))
	}
}

func TestPublicYearRecapRequiresFlag(t *testing.T) {
	h := support.New(t, support.WithFeatureFlags(config.FeatureFlags{YearRecapPublicEnabled: false}))
	ownerID, _ := h.InsertUser(t, 99103)
	support.SeedYearRecapSnapshot(t, h.Pool, ownerID, 2026, false)
	resp := h.GET(t, fmt.Sprintf("/api/users/%s/year-recap/2026", ownerID), "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestTasteQuizCanPlayInsufficientCards(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 99201)
	guesserID, guesserTok := h.InsertUser(t, 99202)
	_ = guesserID
	support.SeedRatedCards(t, h.Pool, ownerID, 5, 992100)

	resp := h.GET(t, fmt.Sprintf("/api/taste-quiz/can-play?owner_id=%s", ownerID), guesserTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		CanPlay         bool   `json:"can_play"`
		Reason          string `json:"reason"`
		OwnerRatedCount int    `json:"owner_rated_count"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.CanPlay || body.Reason != "owner_insufficient_cards" || body.OwnerRatedCount != 5 {
		t.Fatalf("bad %+v", body)
	}
	_ = ownerTok
}

func TestTasteQuizGetSession(t *testing.T) {
	h := support.New(t)
	ownerID, _ := h.InsertUser(t, 99211)
	guesserID, guesserTok := h.InsertUser(t, 99212)
	sessionID := support.SeedTasteQuizSession(t, h.Pool, guesserID, ownerID)

	resp := h.GET(t, fmt.Sprintf("/api/taste-quiz/sessions/%s", sessionID), guesserTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		ID        string `json:"id"`
		CardCount int    `json:"card_count"`
		Status    string `json:"status"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.ID != sessionID.String() || body.CardCount != 1 || body.Status != "active" {
		t.Fatalf("bad %+v", body)
	}
}

func TestTasteQuizResolveInviteOwnerOpensOwnInvite(t *testing.T) {
	h := support.New(t)
	ownerID, ownerTok := h.InsertUser(t, 99220)
	support.SeedRatedCards(t, h.Pool, ownerID, 10, 992199)
	support.SeedTasteQuizInvite(t, h.Pool, ownerID, "tok-own-invite")

	resp := h.GET(t, "/api/taste-quiz/invites/tok-own-invite", ownerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		CanPlay bool    `json:"can_play"`
		Reason  *string `json:"reason"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.CanPlay || body.Reason == nil || *body.Reason != "cannot_play_self" {
		t.Fatalf("bad %+v", body)
	}
}

func TestTasteQuizResolveInvite(t *testing.T) {
	h := support.New(t)
	ownerID, _ := h.InsertUser(t, 99221)
	_, guesserTok := h.InsertUser(t, 99222)
	support.SeedRatedCards(t, h.Pool, ownerID, 10, 992200)
	support.SeedTasteQuizInvite(t, h.Pool, ownerID, "tok-integration")

	resp := h.GET(t, "/api/taste-quiz/invites/tok-integration", guesserTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		InviteToken string `json:"invite_token"`
		CanPlay     bool   `json:"can_play"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.InviteToken != "tok-integration" || !body.CanPlay {
		t.Fatalf("bad %+v", body)
	}
}

func TestFeedPostGetAndComments(t *testing.T) {
	h := support.New(t)
	uid, tok := h.InsertUser(t, 99301)
	postID := support.SeedFeedPost(t, h.Pool, uid, "hello feed")
	support.SeedFeedPostComment(t, h.Pool, postID, uid, "first comment", nil)

	resp := h.GET(t, fmt.Sprintf("/api/feed-posts/%d", postID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get post status %d", resp.StatusCode)
	}
	var post struct {
		Kind            string `json:"kind"`
		Body            string `json:"body"`
		CommentsCount   int    `json:"comments_count"`
		CommentsPreview []struct {
			Text      string `json:"text"`
			Reactions struct {
				Counts            []any `json:"counts"`
				MyReactionTypeIDs []int `json:"my_reaction_type_ids"`
			} `json:"reactions"`
		} `json:"comments_preview"`
	}
	decodeJSON(t, resp.Body, &post)
	if post.Kind != "feed_post" || post.Body != "hello feed" {
		t.Fatalf("bad post %+v", post)
	}
	if post.CommentsCount < 1 {
		t.Fatalf("comments_count=%d want >0", post.CommentsCount)
	}
	if len(post.CommentsPreview) != 1 {
		t.Fatalf("comments_preview len=%d want 1", len(post.CommentsPreview))
	}
	if post.CommentsPreview[0].Text != "first comment" {
		t.Fatalf("preview text %q", post.CommentsPreview[0].Text)
	}
	if post.CommentsPreview[0].Reactions.Counts == nil || post.CommentsPreview[0].Reactions.MyReactionTypeIDs == nil {
		t.Fatalf("preview reactions missing %+v", post.CommentsPreview[0].Reactions)
	}

	resp = h.GET(t, fmt.Sprintf("/api/feed-posts/%d/comments", postID), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("comments status %d", resp.StatusCode)
	}
	var comments struct {
		Items []struct {
			Text string `json:"text"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &comments)
	if len(comments.Items) != 1 || comments.Items[0].Text != "first comment" {
		t.Fatalf("bad comments %+v", comments)
	}
}

func TestFeedPostMediaUnsafeKey404(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/feed-posts/media/evil/../../../etc/passwd", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
	_, _ = io.ReadAll(resp.Body)
}
