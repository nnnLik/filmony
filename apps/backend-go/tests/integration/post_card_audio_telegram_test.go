//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/internal/telegram"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPostCardAudioSendTelegram_sent(t *testing.T) {
	const botToken = "audio-test-bot-token"
	var gotMultipart bool
	tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/bot"+botToken+"/sendDocument" {
			http.NotFound(w, r)
			return
		}
		gotMultipart = strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data")
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	t.Cleanup(tg.Close)
	restoreAPI := telegram.SetAPIBaseForTest(tg.URL)
	t.Cleanup(restoreAPI)

	audioKey := "user_media/movie_card_audio/test-audio.mp3"
	h := support.New(t,
		support.WithTelegramBotToken(botToken),
		support.WithTelegramBotUsername("filmony_test_bot"),
		support.WithReactionGetter(s3.StaticGetter{Fn: func(_ context.Context, key string) (s3.ObjectResult, error) {
			if key != audioKey {
				return s3.ObjectResult{}, fmt.Errorf("unexpected key %q", key)
			}
			return s3.ObjectResult{Body: []byte("fake-audio"), ContentType: "audio/mpeg"}, nil
		}}),
	)
	_, tok := h.InsertUser(t, 992_101)
	kpID := 7702101
	filmID := support.SeedFilm(t, h.Pool, kpID, "Audio TG Film", []string{"драма"}, 772101, "Dir")
	createBody := fmt.Sprintf(`{
  "film_id": %d,
  "rating": 8,
  "company": "alone",
  "mood_before": "relax",
  "mood_after": "enjoyed",
  "custom_tags": []
}`, filmID)
	resp := h.POSTJSONAuth(t, "/api/cards", createBody, tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status %d", resp.StatusCode)
	}
	var created struct {
		ID int `json:"id"`
	}
	decodeJSON(t, resp.Body, &created)
	audioURL := "https://cdn.example/bucket/" + audioKey
	_, err := h.Pool.Exec(context.Background(), `UPDATE user_card SET audio_url = $2 WHERE id = $1`, created.ID, audioURL)
	if err != nil {
		t.Fatalf("set audio_url: %v", err)
	}

	sendResp := h.POSTJSONAuth(t, fmt.Sprintf("/api/cards/%d/audio/send-telegram", created.ID), "", tok)
	if sendResp.StatusCode != http.StatusOK {
		t.Fatalf("send status %d body %s", sendResp.StatusCode, readBody(t, sendResp))
	}
	var body map[string]string
	decodeJSON(t, sendResp.Body, &body)
	if body["status"] != "sent" {
		t.Fatalf("body %+v", body)
	}
	if !gotMultipart {
		t.Fatal("expected multipart sendDocument request")
	}
}
