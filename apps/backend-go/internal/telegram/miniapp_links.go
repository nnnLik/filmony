package telegram

import (
	"fmt"
	"html"
	"os"
	"strconv"
	"strings"
)

const defaultLinkLabel = "Открыть в Filmony"

func resolveBotUsername(botUsername string) string {
	if strings.TrimSpace(botUsername) != "" {
		return strings.TrimPrefix(strings.TrimSpace(botUsername), "@")
	}
	raw := os.Getenv("TELEGRAM_BOT_USERNAME")
	return strings.TrimPrefix(strings.TrimSpace(raw), "@")
}

func miniAppURL(botUsername, startApp string) string {
	name := resolveBotUsername(botUsername)
	if name == "" || startApp == "" {
		return ""
	}
	return "https://t.me/" + name + "/app?startapp=" + startApp
}

// HTMLCardDeepLinkBlock mirrors html_card_deep_link_block (botUsername may be empty → env).
func HTMLCardDeepLinkBlock(botUsername string, cardID int, linkText string) string {
	u := miniAppURL(botUsername, "c"+strconv.Itoa(cardID))
	return htmlDeepLink(u, linkText, defaultLinkLabel)
}

func HTMLFeedPostDeepLinkBlock(botUsername string, postID int, linkText string) string {
	u := miniAppURL(botUsername, "p"+strconv.Itoa(postID))
	return htmlDeepLink(u, linkText, "Открыть пост в ленте")
}

func HTMLAchievementDeepLinkBlock(botUsername, slug, linkText string) string {
	u := miniAppURL(botUsername, "a"+slug)
	return htmlDeepLink(u, linkText, "Посмотреть достижение")
}

func HTMLRecapDeepLinkBlock(botUsername string, year, month int, linkText string) string {
	u := miniAppURL(botUsername, fmt.Sprintf("mr%d-%d", year, month))
	return htmlDeepLink(u, linkText, "Посмотреть итоги месяца")
}

func HTMLWeeklyDigestDeepLinkBlock(botUsername, periodKey, linkText string) string {
	u := miniAppURL(botUsername, "wd"+periodKey)
	return htmlDeepLink(u, linkText, "Открыть сводку недели")
}

func HTMLAppDeepLinkBlock(botUsername, linkText string) string {
	name := resolveBotUsername(botUsername)
	if name == "" {
		return "📱 Откройте приложение Filmony из Telegram"
	}
	u := "https://t.me/" + name + "/app"
	return htmlDeepLink(u, linkText, defaultLinkLabel)
}

func htmlDeepLink(url, linkText, fallback string) string {
	if url == "" {
		return "📱 Откройте приложение Filmony из Telegram"
	}
	label := linkText
	if label == "" {
		label = fallback
	}
	return `🔗 <a href="` + html.EscapeString(url) + `">` + html.EscapeString(label) + `</a>`
}
