//go:build integration

package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestTelegramInlineQueryEmptyReturnsRecentRatings(t *testing.T) {
	var captured map[string]any
	tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(tg.Close)

	h := support.New(t,
		support.WithTelegramBotToken("inline-token"),
		support.WithTelegramBotUsername("filmony_bot"),
		support.WithTelegramAPIBase(tg.URL),
	)
	userID, _ := h.InsertUser(t, 940001)
	otherID, _ := h.InsertUser(t, 940002)
	support.SeedRatedFilm(t, h.Pool, userID, 881001, "Mine Film", []string{"драма"}, 1, "Dir")
	support.SeedRatedFilm(t, h.Pool, otherID, 881002, "Other Film", []string{"драма"}, 1, "Dir")

	payload := `{"inline_query":{"id":"iq1","query":"","from":{"id":940001}}}`
	resp := h.POSTJSON(t, "/api/telegram/webhook", payload)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if captured["inline_query_id"] != "iq1" {
		t.Fatalf("telegram mock not called: %+v", captured)
	}
	if captured["is_personal"] != true {
		t.Fatalf("expected is_personal, got %+v", captured["is_personal"])
	}
	results, _ := captured["results"].([]any)
	if len(results) == 0 || len(results) > 10 {
		t.Fatalf("results len %d", len(results))
	}
	raw, _ := json.Marshal(results)
	if contains := string(raw); contains != "" {
		if jsonContains(raw, "Other Film") {
			t.Fatal("must not leak another user's ratings")
		}
		if !jsonContains(raw, "Mine Film") {
			t.Fatal("expected own recent rating")
		}
		if jsonContains(raw, "Твоя оценка") && jsonContains(raw, "Other") {
			t.Fatal("foreign rating leaked")
		}
	}
}

func jsonContains(raw []byte, needle string) bool {
	return strings.Contains(string(raw), needle)
}
