//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMyAchievementsRequiresAuth(t *testing.T) {
	h := support.New(t)
	resp := h.GET(t, "/api/me/achievements", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestMyAchievementsReturnsSeededCatalog(t *testing.T) {
	h := support.New(t)
	uid, tok := h.InsertUser(t, 941)
	achID := support.SeedAchievement(t, h.Pool, "test-rated-10", "milestone", "rated", 1, 10, "rated_count")
	support.UnlockAchievement(t, h.Pool, uid, achID)
	resp := h.GET(t, "/api/me/achievements", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			Slug     string `json:"slug"`
			Unlocked bool   `json:"unlocked"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) == 0 {
		t.Fatal("empty items")
	}
	found := false
	for _, it := range body.Items {
		if it.Slug == "test-rated-10" {
			found = true
			if !it.Unlocked {
				t.Fatal("expected unlocked")
			}
		}
	}
	if !found {
		t.Fatal("missing achievement")
	}
}

func TestCompareAchievementsShared(t *testing.T) {
	h := support.New(t)
	viewerID, viewerTok := h.InsertUser(t, 942)
	targetID, _ := h.InsertUser(t, 943)
	achID := support.SeedAchievement(t, h.Pool, "shared-ach", "milestone", "rated", 1, 1, "rated_count")
	support.UnlockAchievement(t, h.Pool, viewerID, achID)
	support.UnlockAchievement(t, h.Pool, targetID, achID)
	resp := h.GET(t, "/api/users/"+targetID.String()+"/achievements/compare", viewerTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Shared []struct {
			Slug string `json:"slug"`
		} `json:"shared"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Shared) != 1 || body.Shared[0].Slug != "shared-ach" {
		t.Fatalf("shared %+v", body.Shared)
	}
}

func TestGamificationPassportAndRatedLists(t *testing.T) {
	h := support.New(t)
	targetID, targetTok := h.InsertUser(t, 944)
	support.SeedRatedFilm(t, h.Pool, targetID, 94401, "Gamification Film", []string{"драма"}, 501, "Director A")

	resp := h.GET(t, "/api/me/gamification", targetTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("gamification status %d", resp.StatusCode)
	}

	passportResp := h.GET(t, "/api/users/"+targetID.String()+"/gamification/passport", targetTok)
	if passportResp.StatusCode != http.StatusOK {
		t.Fatalf("passport status %d", passportResp.StatusCode)
	}
	dirResp := h.GET(t, "/api/users/"+targetID.String()+"/rated-directors", targetTok)
	if dirResp.StatusCode != http.StatusOK {
		t.Fatalf("directors status %d", dirResp.StatusCode)
	}
	var dirBody struct {
		Items []struct {
			KinopoiskID int    `json:"kinopoisk_id"`
			Name        string `json:"name"`
			Count       int    `json:"count"`
		} `json:"items"`
	}
	decodeJSON(t, dirResp.Body, &dirBody)
	if len(dirBody.Items) != 1 || dirBody.Items[0].KinopoiskID != 501 {
		t.Fatalf("directors %+v", dirBody.Items)
	}
	frResp := h.GET(t, "/api/users/"+targetID.String()+"/rated-franchises", targetTok)
	if frResp.StatusCode != http.StatusOK {
		t.Fatalf("franchises status %d", frResp.StatusCode)
	}
}
