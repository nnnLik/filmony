package telegram

import "testing"

func TestChatUnavailable_recognizesBlockedUser(t *testing.T) {
	t.Parallel()
	if !ChatUnavailable(apiResponse{OK: false, ErrorCode: 403, Description: "Forbidden: bot was blocked by the user"}) {
		t.Fatal("expected chat unavailable")
	}
}

func TestChatUnavailable_recognizesChatNotFound(t *testing.T) {
	t.Parallel()
	if !ChatUnavailable(apiResponse{OK: false, ErrorCode: 400, Description: "Bad Request: chat not found"}) {
		t.Fatal("expected chat unavailable")
	}
}
