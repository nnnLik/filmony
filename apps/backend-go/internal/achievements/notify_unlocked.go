package achievements

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	tg "github.com/filmony/filmony/backend-go/internal/telegram"
)

var kindLabels = map[string]string{
	"collection": "Коллекция пройдена",
	"milestone":  "Новая веха",
	"marathon":   "Марафон",
}

// NotifyUnlocked sends Telegram DMs for newly unlocked achievements (idempotent via notified_at).
func NotifyUnlocked(ctx context.Context, queries *db.Queries, pool *pgxpool.Pool, botToken, botUsername, userID string, slugsJSON string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil
	}
	var slugs []string
	if err := json.Unmarshal([]byte(slugsJSON), &slugs); err != nil {
		return err
	}
	for _, slug := range slugs {
		slug = strings.TrimSpace(slug)
		if slug == "" {
			continue
		}
		if err := notifyOneUnlocked(ctx, queries, pool, botToken, botUsername, uid, slug); err != nil {
			return err
		}
	}
	return nil
}

func notifyOneUnlocked(ctx context.Context, queries *db.Queries, pool *pgxpool.Pool, botToken, botUsername string, userID uuid.UUID, slug string) error {
	row, err := queries.GetUserAchievementNotifyRowBySlug(ctx, db.GetUserAchievementNotifyRowBySlugParams{
		UserID: pgconv.UUID(userID),
		Slug:   slug,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil
		}
		return err
	}
	if row.NotifiedAt.Valid {
		return nil
	}
	unlockContext := row.UnlockContext
	kind := row.Kind
	title := row.Title
	description := pgconv.TextPtr(row.Description)
	rarity := pgconv.NumericPtr(row.RarityPercent)
	holders := int(row.HoldersCount)
	chat, ok, err := tg.TelegramChatID(ctx, pool, userID)
	if err != nil || !ok {
		return err
	}
	body := buildAchievementMessage(botUsername, kind, title, description, unlockContext, rarity, holders, slug)
	if err := tg.DeliverHTMLEngagement(ctx, botToken, chat, body, nil); err != nil {
		return err
	}
	now := time.Now().UTC()
	return queries.MarkUserAchievementNotified(ctx, db.MarkUserAchievementNotifiedParams{
		ID:         row.ID,
		NotifiedAt: pgtype.Timestamptz{Time: now, Valid: true},
	})
}

func buildAchievementMessage(botUser, kind, title string, description *string, unlockContext []byte, rarity *float64, holders int, slug string) string {
	label := kindLabels[kind]
	if label == "" {
		label = "Достижение"
	}
	lines := []string{
		fmt.Sprintf("🏆 <b>%s</b>", html.EscapeString(label)),
		"",
		"<b>" + html.EscapeString(title) + "</b>",
	}
	if description != nil && strings.TrimSpace(*description) != "" {
		lines = append(lines, html.EscapeString(strings.TrimSpace(*description)))
	}
	if ctxLine := formatUnlockContextLine(unlockContext); ctxLine != "" {
		lines = append(lines, ctxLine)
	}
	if rarityLine := formatRarityLine(rarity, holders); rarityLine != "" {
		lines = append(lines, rarityLine)
	}
	lines = append(lines, "", tg.HTMLAchievementDeepLinkBlock(botUser, slug, ""))
	return strings.Join(lines, "\n")
}

func formatRarityLine(rarity *float64, holders int) string {
	if rarity == nil {
		return ""
	}
	v := *rarity
	formatted := fmt.Sprintf("%.1f", v)
	if v < 0.1 {
		formatted = fmt.Sprintf("%.2f", v)
	}
	return fmt.Sprintf("Получили %s%% пользователей (%d)", formatted, holders)
}

func formatUnlockContextLine(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	var ctx map[string]any
	if err := json.Unmarshal(raw, &ctx); err != nil {
		return ""
	}
	if v, ok := ctx["director_name"]; ok {
		return "Режиссёр: " + html.EscapeString(fmt.Sprint(v))
	}
	if v, ok := ctx["franchise_label"]; ok {
		return "Франшиза: " + html.EscapeString(fmt.Sprint(v))
	}
	if v, ok := ctx["franchise_key"]; ok {
		return "Франшиза: " + html.EscapeString(fmt.Sprint(v))
	}
	return ""
}
