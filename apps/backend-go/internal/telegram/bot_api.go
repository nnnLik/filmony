package telegram

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

var (
	apiBaseMu  sync.RWMutex
	apiBaseURL = "https://api.telegram.org"
)

// APIBase returns the Telegram Bot API origin (override in tests via SetAPIBaseForTest).
func APIBase() string {
	apiBaseMu.RLock()
	defer apiBaseMu.RUnlock()
	return apiBaseURL
}

// SetAPIBaseForTest temporarily overrides the Bot API base URL.
func SetAPIBaseForTest(base string) func() {
	apiBaseMu.Lock()
	old := apiBaseURL
	apiBaseURL = strings.TrimRight(base, "/")
	apiBaseMu.Unlock()
	return func() {
		apiBaseMu.Lock()
		apiBaseURL = old
		apiBaseMu.Unlock()
	}
}

func botMethodURL(botToken, method string) string {
	return fmt.Sprintf("%s/bot%s/%s", APIBase(), botToken, method)
}

type apiResponse struct {
	OK          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
}

func decodeAPIResponse(resp *http.Response) (apiResponse, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return apiResponse{}, err
	}
	var out apiResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return apiResponse{}, err
	}
	return out, nil
}

// ChatUnavailable reports whether a Telegram error means the user cannot receive DMs from the bot.
func ChatUnavailable(payload apiResponse) bool {
	if payload.OK {
		return false
	}
	desc := strings.ToLower(strings.TrimSpace(payload.Description))
	code := payload.ErrorCode
	if code == 400 && (strings.Contains(desc, "chat not found") || strings.Contains(desc, "peer_id_invalid")) {
		return true
	}
	if code != 403 {
		return false
	}
	markers := []string{
		"can't initiate conversation",
		"blocked by the user",
		"bot was blocked",
		"user is deactivated",
	}
	for _, m := range markers {
		if strings.Contains(desc, m) {
			return true
		}
	}
	return false
}
