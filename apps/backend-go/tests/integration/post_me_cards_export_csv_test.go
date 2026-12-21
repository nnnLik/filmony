package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/telegram"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestPostMeCardsExportCSV_sent(t *testing.T) {
	const botToken = "export-test-bot-token"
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

	h := support.New(t,
		support.WithTelegramBotToken(botToken),
		support.WithTelegramBotUsername("filmony_test_bot"),
	)
	_, tok := h.InsertUser(t, 992_001)

	resp := h.POSTJSONAuth(t, "/api/me/cards/export-csv", "{}", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d body %s", resp.StatusCode, readBody(t, resp))
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "sent" {
		t.Fatalf("body %+v", body)
	}
	if !gotMultipart {
		t.Fatal("expected multipart sendDocument request")
	}
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(b)
}
