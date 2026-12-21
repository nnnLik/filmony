package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// NotifyUser sends a Telegram message to the user's telegram_user_id.
func NotifyUser(ctx context.Context, pool *pgxpool.Pool, botToken string, userID uuid.UUID, text string) error {
	if strings.TrimSpace(botToken) == "" || pool == nil || text == "" {
		return nil
	}
	tg, err := db.New(pool).GetUserTelegramUserIDByID(ctx, pgconv.UUID(userID))
	if err != nil {
		return err
	}
	form := url.Values{}
	form.Set("chat_id", fmt.Sprintf("%d", tg))
	form.Set("text", text)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+botToken+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var body map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return fmt.Errorf("telegram status %d", resp.StatusCode)
	}
	return nil
}
