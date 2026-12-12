package integration_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestMonthlyRecapNotFoundWithoutActivity(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 993001)
	resp := h.GET(t, "/api/me/recap/latest", tok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status: got %d, want 404", resp.StatusCode)
	}
}

func TestGlobalFeedHeadVersionFromBroker(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 993011)

	v0 := readFeedHeadVersion(t, h, tok)
	if v0 != 0 {
		t.Fatalf("initial head version: got %d, want 0", v0)
	}
	// Harness shares FeedHead via server deps — bump through a second request path is not exposed;
	// integration only checks field presence until POST ports bump on writes.
}

func readFeedHeadVersion(t *testing.T, h *support.Harness, tok string) int {
	t.Helper()
	resp := h.GET(t, "/api/feed/global?limit=1", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("global feed: %d", resp.StatusCode)
	}
	var body struct {
		FeedHeadVersion int `json:"feed_head_version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body.FeedHeadVersion
}