package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// DeliverHTMLEngagement sends one HTML message; swallows typical recipient errors.
func DeliverHTMLEngagement(ctx context.Context, botToken string, chatID int64, htmlText string, replyMarkup map[string]any) error {
	if strings.TrimSpace(botToken) == "" || chatID == 0 || strings.TrimSpace(htmlText) == "" {
		return nil
	}
	form := url.Values{}
	form.Set("chat_id", fmt.Sprintf("%d", chatID))
	form.Set("text", htmlText)
	form.Set("parse_mode", "HTML")
	if replyMarkup != nil {
		b, err := json.Marshal(replyMarkup)
		if err != nil {
			return err
		}
		form.Set("reply_markup", string(b))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+botToken+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		// 403 blocked / chat not found — same as Python TelegramChatUnavailable
		if resp.StatusCode == 403 || resp.StatusCode == 400 {
			return nil
		}
		return fmt.Errorf("telegram status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// TelegramChatID resolves telegram_user_id for a profile user id.
func TelegramChatID(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (int64, bool, error) {
	tg, err := db.New(pool).GetUserTelegramUserIDByID(ctx, pgconv.UUID(userID))
	if err != nil {
		return 0, false, err
	}
	if tg == 0 {
		return 0, false, nil
	}
	return tg, true, nil
}

// ActorDisplayName mirrors Python _format_actor_display.
func ActorDisplayName(displayName, firstName, lastName, profileSlug *string) string {
	if displayName != nil && strings.TrimSpace(*displayName) != "" {
		return strings.TrimSpace(*displayName)
	}
	parts := []string{}
	if firstName != nil {
		parts = append(parts, strings.TrimSpace(*firstName))
	}
	if lastName != nil {
		parts = append(parts, strings.TrimSpace(*lastName))
	}
	joined := strings.TrimSpace(strings.Join(parts, " "))
	if joined != "" {
		return joined
	}
	if profileSlug != nil && strings.TrimSpace(*profileSlug) != "" {
		return strings.TrimSpace(*profileSlug)
	}
	return "Пользователь"
}

// SendHTML delivers one HTML message (engagement notifications).
func SendHTML(ctx context.Context, botToken string, chatID int64, htmlText string) error {
	return DeliverHTMLEngagement(ctx, botToken, chatID, htmlText, nil)
}

// SendPhotoHTML sends a photo by URL with HTML caption; falls back handled by caller.
func SendPhotoHTML(ctx context.Context, botToken string, chatID int64, photoURL, caption string) error {
	if strings.TrimSpace(botToken) == "" || chatID == 0 || strings.TrimSpace(photoURL) == "" {
		return nil
	}
	form := url.Values{}
	form.Set("chat_id", fmt.Sprintf("%d", chatID))
	form.Set("photo", photoURL)
	if caption != "" {
		form.Set("caption", caption)
		form.Set("parse_mode", "HTML")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+botToken+"/sendPhoto", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == 403 || resp.StatusCode == 400 {
			return nil
		}
		return fmt.Errorf("telegram sendPhoto status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}
