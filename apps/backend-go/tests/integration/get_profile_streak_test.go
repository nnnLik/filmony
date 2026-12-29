//go:build integration

package integration_test

import (
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestProfileStreakZeroForNewUser(t *testing.T) {
	h := support.New(t)
	_, tok := h.InsertUser(t, 930011)
	resp := h.GET(t, "/api/profile/streak", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Current       int     `json:"current"`
		LastCompleted int     `json:"last_completed"`
		Broken        bool    `json:"broken"`
		LastRated     *string `json:"last_rated"`
	}
	decodeJSON(t, resp.Body, &body)
	if body.Current != 0 || body.LastCompleted != 0 || body.Broken || body.LastRated != nil {
		t.Fatalf("unexpected streak payload: %+v", body)
	}
}
