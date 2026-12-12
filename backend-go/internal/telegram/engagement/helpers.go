package engagement

import (
	"context"
	"encoding/json"
	"html"
	"strconv"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	tg "github.com/filmony/filmony/backend-go/internal/telegram"
)

var inlineTokenRE = regexp.MustCompile(`⟦[^⟧]+⟧`)

type userRow struct {
	DisplayName *string
	FirstName   *string
	LastName    *string
	ProfileSlug *string
	TelegramID  *int64
}

func loadUser(ctx context.Context, e Env, id uuid.UUID) (userRow, error) {
	var u userRow
	err := e.Pool.QueryRow(ctx, `
SELECT display_name, first_name, last_name, profile_slug, telegram_user_id
FROM "user" WHERE id = $1`, id).Scan(&u.DisplayName, &u.FirstName, &u.LastName, &u.ProfileSlug, &u.TelegramID)
	return u, err
}

func actorHTML(u userRow) string {
	return html.EscapeString(tg.ActorDisplayName(u.DisplayName, u.FirstName, u.LastName, u.ProfileSlug))
}

func deliverUser(ctx context.Context, e Env, recipient uuid.UUID, body string) error {
	chat, ok, err := tg.TelegramChatID(ctx, e.Pool, recipient)
	if err != nil || !ok {
		return err
	}
	return tg.DeliverHTMLEngagement(ctx, e.BotToken, chat, body, nil)
}

func deliverChat(ctx context.Context, e Env, chatID int64, body string) error {
	return tg.DeliverHTMLEngagement(ctx, e.BotToken, chatID, body, nil)
}

func snippetText(raw string, maxLen int) string {
	clean := inlineTokenRE.ReplaceAllString(raw, " ")
	clean = strings.Join(strings.Fields(clean), " ")
	clean = strings.TrimSpace(clean)
	if utf8.RuneCountInString(clean) <= maxLen {
		return clean
	}
	runes := []rune(clean)
	if len(runes) <= maxLen {
		return clean
	}
	return string(runes[:maxLen-1]) + "…"
}

const (
	maxCountryLabel  = 28
	maxDirectorLabel = 40
)

func primaryCountryLabel(countriesJSON []byte) string {
	if len(countriesJSON) == 0 {
		return ""
	}
	var countries []string
	if err := json.Unmarshal(countriesJSON, &countries); err != nil {
		return ""
	}
	for _, raw := range countries {
		label := strings.TrimSpace(raw)
		if label != "" && utf8.RuneCountInString(label) <= maxCountryLabel {
			return label
		}
	}
	return ""
}

func truncateLabel(label string, maxLen int) string {
	clean := strings.TrimSpace(label)
	if utf8.RuneCountInString(clean) <= maxLen {
		return clean
	}
	runes := []rune(clean)
	return strings.TrimRight(string(runes[:maxLen-1]), " ") + "…"
}

func formatFilmMetaHTMLLine(directorName *string, countriesJSON []byte) string {
	var parts []string
	if directorName != nil {
		d := strings.TrimSpace(*directorName)
		if d != "" {
			parts = append(parts, "🎬 "+html.EscapeString(truncateLabel(d, maxDirectorLabel)))
		}
	}
	if c := primaryCountryLabel(countriesJSON); c != "" {
		parts = append(parts, "🌍 "+html.EscapeString(c))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " · ")
}

func filmTitleHTML(title string, year *int) string {
	raw := strings.TrimSpace(title)
	if raw == "" {
		raw = "Фильм"
	}
	esc := html.EscapeString(raw)
	if year != nil {
		return "«" + esc + "» (" + itoa(*year) + ")"
	}
	return "«" + esc + "»"
}

func isNotFound(err error) bool {
	return err == pgx.ErrNoRows
}

func itoa(n int) string {
	return strconv.Itoa(n)
}