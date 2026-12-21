package telegram

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrChatUnavailable means the user has not started the bot or blocked it.
	ErrChatUnavailable = errors.New("telegram chat unavailable")
	// ErrDeliveryFailed is a non-recipient Telegram API or transport failure.
	ErrDeliveryFailed = errors.New("telegram delivery failed")
)

// SendDocument uploads a file blob as a Telegram document.
func SendDocument(ctx context.Context, botToken string, chatID int64, filename, contentType string, document []byte, caption string) error {
	if strings.TrimSpace(botToken) == "" {
		return ErrDeliveryFailed
	}
	if chatID == 0 {
		return ErrChatUnavailable
	}
	if contentType == "" {
		contentType = "text/csv"
	}

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("chat_id", strconv.FormatInt(chatID, 10))
	if caption != "" {
		_ = w.WriteField("caption", caption)
	}
	docHeader := make(textproto.MIMEHeader)
	docHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name="document"; filename="%s"`, strings.ReplaceAll(filename, `"`, `\"`)))
	docHeader.Set("Content-Type", contentType)
	part, err := w.CreatePart(docHeader)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryFailed, err)
	}
	if _, err := part.Write(document); err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryFailed, err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryFailed, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, botMethodURL(botToken, "sendDocument"), &body)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryFailed, err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryFailed, err)
	}
	defer resp.Body.Close()

	payload, err := decodeAPIResponse(resp)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryFailed, err)
	}
	if payload.OK {
		return nil
	}
	if ChatUnavailable(payload) {
		return ErrChatUnavailable
	}
	return fmt.Errorf("%w: %s", ErrDeliveryFailed, payload.Description)
}
