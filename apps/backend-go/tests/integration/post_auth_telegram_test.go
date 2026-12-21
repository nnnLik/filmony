//go:build integration

package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func TestAuthTelegramAcceptsInitDataCamelCase(t *testing.T) {
	token := support.TestTelegramBotToken
	h := support.New(t, support.WithTelegramBotToken(token))
	userID, _ := h.InsertUser(t, 991001)
	initData := support.SignTelegramInitData(token, 991001)

	body, err := json.Marshal(map[string]string{"initData": initData})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := h.POSTJSON(t, "/api/auth/telegram", string(body))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var auth map[string]any
	decodeJSON(t, resp.Body, &auth)
	if auth["account_kind"] != "member" {
		t.Fatalf("account_kind %v", auth["account_kind"])
	}
	if auth["id"] != userID.String() {
		t.Fatalf("id %v want %s", auth["id"], userID)
	}
	if tok, _ := auth["access_token"].(string); tok == "" {
		t.Fatal("missing access_token")
	}
}

func TestAuthTelegramAcceptsInitDataSnakeCase(t *testing.T) {
	token := support.TestTelegramBotToken
	h := support.New(t, support.WithTelegramBotToken(token))
	initData := support.SignTelegramInitData(token, 991002)

	resp := h.POSTJSON(t, "/api/auth/telegram", fmt.Sprintf(`{"init_data":%q}`, initData))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var auth map[string]any
	decodeJSON(t, resp.Body, &auth)
	if auth["account_kind"] != "gate_pending" {
		t.Fatalf("account_kind %v", auth["account_kind"])
	}
}

func TestAuthTelegramRejectsEmptyInitDataCamelCaseKey(t *testing.T) {
	h := support.New(t, support.WithTelegramBotToken(support.TestTelegramBotToken))
	resp := h.POSTJSON(t, "/api/auth/telegram", `{"initData":""}`)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d want 401", resp.StatusCode)
	}
}
