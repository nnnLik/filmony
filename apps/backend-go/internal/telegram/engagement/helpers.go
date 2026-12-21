package engagement

import (
	"context"
	"encoding/json"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	row, err := db.New(e.Pool).GetUserEngagementRowByID(ctx, pgconv.UUID(id))
	if err != nil {
		return userRow{}, err
	}
	var u userRow
	u.DisplayName = pgconv.TextPtr(row.DisplayName)
	u.FirstName = pgconv.TextPtr(row.FirstName)
	u.LastName = pgconv.TextPtr(row.LastName)
	if row.ProfileSlug != "" {
		slug := row.ProfileSlug
		u.ProfileSlug = &slug
	}
	if row.TelegramUserID != 0 {
		tgID := row.TelegramUserID
		u.TelegramID = &tgID
	}
	return u, nil
}

func actorHTML(u userRow) string {
	return html.EscapeString(tg.ActorDisplayName(u.DisplayName, u.FirstName, u.LastName, u.ProfileSlug))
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
