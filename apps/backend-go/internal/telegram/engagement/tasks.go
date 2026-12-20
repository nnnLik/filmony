package engagement

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log/slog"
	"math"
	"strings"

	"github.com/google/uuid"

	tg "github.com/filmony/filmony/backend-go/internal/telegram"
)

// RunNotifyCommentReply handles tasks.telegram_engagement.notify_comment_reply.
func RunNotifyCommentReply(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID     string `json:"actor_user_id"`
		CardID          int    `json:"card_id"`
		ParentCommentID int    `json:"parent_comment_id"`
		ReplyText       string `json:"reply_text"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	var parentAuthor uuid.UUID
	err = e.Pool.QueryRow(ctx, `SELECT user_id FROM card_comment WHERE id = $1`, p.ParentCommentID).Scan(&parentAuthor)
	if isNotFound(err) || parentAuthor == actorID {
		return nil
	}
	if err != nil {
		return err
	}
	actor, err := loadUser(ctx, e, actorID)
	if err != nil {
		return err
	}
	recipient, err := loadUser(ctx, e, parentAuthor)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	var director *string
	var countries []byte
	_ = e.Pool.QueryRow(ctx, `
SELECT f.primary_director_name, f.countries
FROM film f JOIN user_card uc ON uc.film_id = f.id WHERE uc.id = $1`, p.CardID).Scan(&director, &countries)
	meta := formatFilmMetaHTMLLine(director, countries)
	lines := []string{"💬 Новый ответ"}
	if meta != "" {
		lines = append(lines, "", meta)
	}
	snip := html.EscapeString(snippetText(p.ReplyText, 160))
	lines = append(lines, "", "👤 <b>"+actorHTML(actor)+"</b>", "📝 <i>«"+snip+"»</i>", "",
		tg.HTMLCardDeepLinkBlock(e.BotUsername, p.CardID, ""))
	return deliverChat(ctx, e, *recipient.TelegramID, strings.Join(lines, "\n"))
}

// RunNotifyMovieCardRootComment handles notify_movie_card_root_comment.
func RunNotifyMovieCardRootComment(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID string `json:"actor_user_id"`
		CardID      int    `json:"card_id"`
		CommentText string `json:"comment_text"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	var owner uuid.UUID
	var title string
	var year *int
	var director *string
	var countries []byte
	err = e.Pool.QueryRow(ctx, `
SELECT uc.user_id, f.title, f.year, f.primary_director_name, f.countries
FROM user_card uc
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.id = $1`, p.CardID).Scan(&owner, &title, &year, &director, &countries)
	if isNotFound(err) || owner == actorID {
		return nil
	}
	if err != nil {
		return err
	}
	actor, err := loadUser(ctx, e, actorID)
	if err != nil {
		return err
	}
	recipient, err := loadUser(ctx, e, owner)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	titleSafe := html.EscapeString(strings.TrimSpace(title))
	if titleSafe == "" {
		titleSafe = "Фильм"
	}
	yearPart := ""
	if year != nil {
		yearPart = html.EscapeString(fmt.Sprintf(" (%d)", *year))
	}
	meta := formatFilmMetaHTMLLine(director, countries)
	snip := html.EscapeString(snippetText(p.CommentText, 160))
	lines := []string{
		"💬 Новый комментарий к вашей карточке", "",
		"🎬 <b>" + titleSafe + "</b>" + yearPart,
	}
	if meta != "" {
		lines = append(lines, meta)
	}
	lines = append(lines, "", "👤 <b>"+actorHTML(actor)+"</b>", "📝 <i>«"+snip+"»</i>", "",
		tg.HTMLCardDeepLinkBlock(e.BotUsername, p.CardID, ""))
	return deliverChat(ctx, e, *recipient.TelegramID, strings.Join(lines, "\n"))
}

// RunNotifyFeedPostRootComment handles notify_feed_post_root_comment.
func RunNotifyFeedPostRootComment(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID string `json:"actor_user_id"`
		FeedPostID  int    `json:"feed_post_id"`
		CommentText string `json:"comment_text"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	var owner uuid.UUID
	var body string
	err = e.Pool.QueryRow(ctx, `SELECT user_id, body FROM feed_post WHERE id = $1`, p.FeedPostID).Scan(&owner, &body)
	if isNotFound(err) || owner == actorID {
		return nil
	}
	if err != nil {
		return err
	}
	actor, _ := loadUser(ctx, e, actorID)
	recipient, err := loadUser(ctx, e, owner)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	preview := html.EscapeString(snippetText(body, 120))
	if preview == "" {
		preview = "Пост"
	}
	snip := html.EscapeString(snippetText(p.CommentText, 160))
	lines := []string{
		"💬 Новый комментарий к вашему посту", "",
		"📄 <b>" + preview + "</b>", "",
		"👤 <b>" + actorHTML(actor) + "</b>",
		"📝 <i>«" + snip + "»</i>", "",
		tg.HTMLFeedPostDeepLinkBlock(e.BotUsername, p.FeedPostID, ""),
	}
	return deliverChat(ctx, e, *recipient.TelegramID, strings.Join(lines, "\n"))
}

// RunNotifyFeedPostCommentReply handles notify_feed_post_comment_reply.
func RunNotifyFeedPostCommentReply(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID     string `json:"actor_user_id"`
		FeedPostID      int    `json:"feed_post_id"`
		ParentCommentID int    `json:"parent_comment_id"`
		ReplyText       string `json:"reply_text"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	var parentAuthor uuid.UUID
	var postID int
	err = e.Pool.QueryRow(ctx, `SELECT user_id, feed_post_id FROM feed_post_comment WHERE id = $1`,
		p.ParentCommentID).Scan(&parentAuthor, &postID)
	if isNotFound(err) || postID != p.FeedPostID || parentAuthor == actorID {
		return nil
	}
	if err != nil {
		return err
	}
	actor, _ := loadUser(ctx, e, actorID)
	recipient, err := loadUser(ctx, e, parentAuthor)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	snip := html.EscapeString(snippetText(p.ReplyText, 160))
	lines := []string{
		"💬 Новый ответ", "",
		"👤 <b>" + actorHTML(actor) + "</b>",
		"📝 <i>«" + snip + "»</i>", "",
		tg.HTMLFeedPostDeepLinkBlock(e.BotUsername, p.FeedPostID, ""),
	}
	return deliverChat(ctx, e, *recipient.TelegramID, strings.Join(lines, "\n"))
}

// RunNotifyReactionAdded handles notify_reaction_added.
func RunNotifyReactionAdded(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID    string `json:"actor_user_id"`
		TargetKind     string `json:"target_kind"`
		TargetID       int    `json:"target_id"`
		ReactionTypeID int    `json:"reaction_type_id"`
	}
	_ = p.ReactionTypeID
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	targetKind := CanonicalReactionTargetKind(p.TargetKind)
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	type targetCtx struct {
		ownerID   uuid.UUID
		cardID    *int
		postID    *int
		snippet   string
		filmTitle *string
		filmYear  *int
		director  *string
		countries []byte
	}
	var ctxInfo *targetCtx
	switch targetKind {
	case "card":
		var owner uuid.UUID
		var filmID *int
		err = e.Pool.QueryRow(ctx, `SELECT user_id, film_id FROM user_card WHERE id = $1`, p.TargetID).Scan(&owner, &filmID)
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		tc := targetCtx{ownerID: owner, cardID: &p.TargetID}
		if filmID != nil {
			_ = e.Pool.QueryRow(ctx, `SELECT title, year, primary_director_name, countries FROM film WHERE id = $1`,
				*filmID).Scan(&tc.filmTitle, &tc.filmYear, &tc.director, &tc.countries)
		}
		ctxInfo = &tc
	case "card_comment":
		var owner uuid.UUID
		var cardID int
		var text string
		err = e.Pool.QueryRow(ctx, `SELECT user_id, card_id, text FROM card_comment WHERE id = $1`, p.TargetID).
			Scan(&owner, &cardID, &text)
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		ctxInfo = &targetCtx{ownerID: owner, cardID: &cardID, snippet: text}
	case "feed_post_comment":
		var owner uuid.UUID
		var postID int
		var text string
		err = e.Pool.QueryRow(ctx, `SELECT user_id, feed_post_id, text FROM feed_post_comment WHERE id = $1`, p.TargetID).
			Scan(&owner, &postID, &text)
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		ctxInfo = &targetCtx{ownerID: owner, postID: &postID, snippet: text}
	case "feed_post":
		var owner uuid.UUID
		var body string
		err = e.Pool.QueryRow(ctx, `SELECT user_id, body FROM feed_post WHERE id = $1`, p.TargetID).Scan(&owner, &body)
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		ctxInfo = &targetCtx{ownerID: owner, postID: &p.TargetID, snippet: body}
	default:
		return nil
	}
	if ctxInfo.ownerID == actorID {
		return nil
	}
	if ctxInfo.cardID == nil && ctxInfo.postID == nil {
		return nil
	}
	actor, _ := loadUser(ctx, e, actorID)
	recipient, err := loadUser(ctx, e, ctxInfo.ownerID)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	var lines []string
	switch targetKind {
	case "card":
		hint := "«…»"
		if ctxInfo.filmTitle != nil {
			hint = filmTitleHTML(*ctxInfo.filmTitle, ctxInfo.filmYear)
		}
		lines = []string{fmt.Sprintf("⭐ <b>%s</b> отреагировал на вашу карточку фильма %s", actorHTML(actor), hint)}
		if meta := formatFilmMetaHTMLLine(ctxInfo.director, ctxInfo.countries); meta != "" {
			lines = append(lines, meta)
		}
		lines = append(lines, "", tg.HTMLCardDeepLinkBlock(e.BotUsername, *ctxInfo.cardID, ""))
	case "feed_post":
		snip := html.EscapeString(snippetText(ctxInfo.snippet, 100))
		if snip == "" {
			snip = "…"
		}
		lines = []string{
			"⭐ Реакция на ваш пост", "",
			"👤 <b>" + actorHTML(actor) + "</b>",
			"📝 <i>«" + snip + "»</i>", "",
			tg.HTMLFeedPostDeepLinkBlock(e.BotUsername, *ctxInfo.postID, ""),
		}
	default:
		snip := html.EscapeString(snippetText(ctxInfo.snippet, 100))
		if snip == "" {
			snip = "…"
		}
		title := "⭐ Реакция на ваш комментарий"
		if ctxInfo.postID != nil {
			title = "⭐ Реакция на ваш комментарий к посту"
		}
		deep, ok := reactionNotificationDeepLink(e, ctxInfo.cardID, ctxInfo.postID)
		if !ok {
			return nil
		}
		lines = []string{
			title, "",
			"👤 <b>" + actorHTML(actor) + "</b>",
			"📝 <i>«" + snip + "»</i>", "",
			deep,
		}
	}
	return deliverChat(ctx, e, *recipient.TelegramID, strings.Join(lines, "\n"))
}

func reactionNotificationDeepLink(e Env, cardID, postID *int) (string, bool) {
	if postID != nil {
		return tg.HTMLFeedPostDeepLinkBlock(e.BotUsername, *postID, ""), true
	}
	if cardID != nil {
		return tg.HTMLCardDeepLinkBlock(e.BotUsername, *cardID, ""), true
	}
	return "", false
}

// RunDeliverSharedMovieCard handles deliver_shared_movie_card.
func RunDeliverSharedMovieCard(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID     string `json:"actor_user_id"`
		CardID          int    `json:"card_id"`
		RecipientUserID string `json:"recipient_user_id"`
		ShareComment    string `json:"share_comment"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	recipientID, err := uuid.Parse(p.RecipientUserID)
	if err != nil {
		return nil
	}
	recipient, err := loadUser(ctx, e, recipientID)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	actor, err := loadUser(ctx, e, actorID)
	if err != nil {
		return err
	}
	var rating float64
	var company, moodBefore, moodAfter string
	var title string
	var year *int
	var poster *string
	err = e.Pool.QueryRow(ctx, `
SELECT uc.rating, uc.company, uc.mood_before, uc.mood_after, f.title, f.year, f.poster_url
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.id = $1 AND uc.user_id = $2`, p.CardID, actorID).Scan(
		&rating, &company, &moodBefore, &moodAfter, &title, &year, &poster)
	if isNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	caption := buildSharedCardCaption(actor, title, year, rating, company, moodBefore, moodAfter, p.CardID, p.ShareComment, e.BotUsername)
	if poster != nil && strings.TrimSpace(*poster) != "" {
		if err := tg.SendPhotoHTML(ctx, e.BotToken, *recipient.TelegramID, strings.TrimSpace(*poster), caption); err == nil {
			return nil
		}
	}
	return tg.SendHTML(ctx, e.BotToken, *recipient.TelegramID, caption)
}

func buildSharedCardCaption(actor userRow, title string, year *int, rating float64, company, moodBefore, moodAfter string, cardID int, shareComment, botUser string) string {
	companyRU := map[string]string{
		"alone": "Один", "partner": "С партнёром", "friends": "С друзьями", "family": "С семьёй",
	}
	moodBeforeRU := map[string]string{
		"relax": "Расслабиться", "laugh": "Поржать", "sad": "Погрустить", "thrill": "Напряжение",
	}
	moodAfterRU := map[string]string{
		"laughed": "Весёлый", "cried": "Плакал", "enjoyed": "Кайфанул", "tense": "Уставший", "wasted_time": "Зря потратил время",
	}
	titleSafe := html.EscapeString(strings.TrimSpace(title))
	if titleSafe == "" {
		titleSafe = "Фильм"
	}
	yearPart := ""
	if year != nil {
		yearPart = html.EscapeString(fmt.Sprintf(" (%d)", *year))
	}
	ratingS := ratingLine(rating)
	moodLine := html.EscapeString(companyRU[company]) + " · " + html.EscapeString(moodBeforeRU[moodBefore]) + " · " + html.EscapeString(moodAfterRU[moodAfter])
	shareLine := ""
	if sc := strings.TrimSpace(shareComment); sc != "" {
		shareLine = "\n\n💬 <b>Комментарий:</b>\n" + html.EscapeString(sc)
	}
	body := fmt.Sprintf(
		"📽 <b>%s</b> делится с вами карточкой\n\n<b>%s</b>%s\n⭐️ Оценка: <b>%s</b>\n%s%s\n\n%s",
		actorHTML(actor), titleSafe, yearPart, html.EscapeString(ratingS), moodLine, shareLine,
		tg.HTMLCardDeepLinkBlock(botUser, cardID, ""),
	)
	if len(body) > 1000 {
		body = body[:999] + "…"
	}
	return body
}

func ratingLine(value float64) string {
	if math.Mod(value, 1) == 0 {
		return fmt.Sprintf("%d", int(value))
	}
	return strings.Replace(fmt.Sprintf("%.1f", value), ".", ",", 1)
}

// RunDeliverTasteQuizCompleteNotification handles deliver_taste_quiz_complete_notification.
func RunDeliverTasteQuizCompleteNotification(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		SessionID     string `json:"session_id"`
		OwnerUserID   string `json:"owner_user_id"`
		GuesserUserID string `json:"guesser_user_id"`
		RoundPoints   string `json:"round_points"`
	}
	_ = p.SessionID
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	ownerID, err := uuid.Parse(p.OwnerUserID)
	if err != nil {
		return nil
	}
	guesserID, err := uuid.Parse(p.GuesserUserID)
	if err != nil {
		return nil
	}
	owner, err := loadUser(ctx, e, ownerID)
	if err != nil || owner.TelegramID == nil {
		return err
	}
	guesser, err := loadUser(ctx, e, guesserID)
	if err != nil {
		return err
	}
	var points float64
	_, _ = fmt.Sscan(p.RoundPoints, &points)
	pointsS := ratingLine(points)
	body := fmt.Sprintf(
		"🎯 <b>%s</b> завершил(а) «Угадай вкус»\n\nОчки за сессию: <b>%s</b> / 10\n\n%s",
		actorHTML(guesser), html.EscapeString(pointsS), tg.HTMLAppDeepLinkBlock(e.BotUsername, "Открыть Filmony"),
	)
	return tg.SendHTML(ctx, e.BotToken, *owner.TelegramID, body)
}

func runForRecipientsJSON(ctx context.Context, e Env, actorID uuid.UUID, idsJSON string, fn func(context.Context, Env, uuid.UUID, uuid.UUID) error) error {
	var raw []string
	if err := json.Unmarshal([]byte(idsJSON), &raw); err != nil {
		return err
	}
	for _, s := range raw {
		rid, err := uuid.Parse(s)
		if err != nil {
			continue
		}
		if err := fn(ctx, e, actorID, rid); err != nil {
			slog.Error("engagement recipient", "err", err, "recipient", rid)
		}
	}
	return nil
}

// RunNotifyFollowersNewUserCard handles notify_followers_new_user_card.
func RunNotifyFollowersNewUserCard(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID          string `json:"actor_user_id"`
		CardID               int    `json:"card_id"`
		RecipientUserIDsJSON string `json:"recipient_user_ids_json"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	return runForRecipientsJSON(ctx, e, actorID, p.RecipientUserIDsJSON, func(ctx context.Context, e Env, actorID, recipientID uuid.UUID) error {
		return notifyFollowerNewUserCard(ctx, e, actorID, p.CardID, recipientID)
	})
}

func notifyFollowerNewUserCard(ctx context.Context, e Env, actorID uuid.UUID, cardID int, recipientID uuid.UUID) error {
	if recipientID == actorID {
		return nil
	}
	recipient, err := loadUser(ctx, e, recipientID)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	actor, err := loadUser(ctx, e, actorID)
	if err != nil {
		return err
	}
	var owner uuid.UUID
	var filmID *int
	var displayTitle *string
	err = e.Pool.QueryRow(ctx, `SELECT user_id, film_id, display_title FROM user_card WHERE id = $1`, cardID).
		Scan(&owner, &filmID, &displayTitle)
	if isNotFound(err) || owner != actorID {
		return nil
	}
	if err != nil {
		return err
	}
	var titleLine string
	var meta string
	if filmID != nil {
		var title string
		var year *int
		var director *string
		var countries []byte
		_ = e.Pool.QueryRow(ctx, `SELECT title, year, primary_director_name, countries FROM film WHERE id = $1`,
			*filmID).Scan(&title, &year, &director, &countries)
		titleLine = "🎬 " + filmTitleHTML(title, year)
		meta = formatFilmMetaHTMLLine(director, countries)
	} else {
		manual := "Карточка"
		if displayTitle != nil && strings.TrimSpace(*displayTitle) != "" {
			manual = strings.TrimSpace(*displayTitle)
		}
		titleLine = "🎬 «" + html.EscapeString(manual) + "»"
	}
	lines := []string{
		fmt.Sprintf("📽 <b>%s</b> опубликовал(а) новую карточку", actorHTML(actor)),
		"", titleLine,
	}
	if meta != "" {
		lines = append(lines, meta)
	}
	lines = append(lines, "", tg.HTMLCardDeepLinkBlock(e.BotUsername, cardID, ""))
	return deliverChat(ctx, e, *recipient.TelegramID, strings.Join(lines, "\n"))
}

// RunNotifyFollowersNewFeedPost handles notify_followers_new_feed_post.
func RunNotifyFollowersNewFeedPost(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID          string `json:"actor_user_id"`
		FeedPostID           int    `json:"feed_post_id"`
		RecipientUserIDsJSON string `json:"recipient_user_ids_json"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	return runForRecipientsJSON(ctx, e, actorID, p.RecipientUserIDsJSON, func(ctx context.Context, e Env, actorID, recipientID uuid.UUID) error {
		if recipientID == actorID {
			return nil
		}
		var owner uuid.UUID
		var body string
		err := e.Pool.QueryRow(ctx, `SELECT user_id, body FROM feed_post WHERE id = $1`, p.FeedPostID).Scan(&owner, &body)
		if isNotFound(err) || owner != actorID {
			return nil
		}
		if err != nil {
			return err
		}
		recipient, err := loadUser(ctx, e, recipientID)
		if err != nil || recipient.TelegramID == nil {
			return err
		}
		actor, _ := loadUser(ctx, e, actorID)
		snip := snippetText(body, 160)
		snipLine := "📝 <i>(без текста)</i>"
		if snip != "" {
			snipLine = "📝 <i>«" + html.EscapeString(snip) + "»</i>"
		}
		msg := strings.Join([]string{
			fmt.Sprintf("✨ <b>%s</b> опубликовал(а) пост в ленте", actorHTML(actor)),
			"", snipLine, "",
			tg.HTMLFeedPostDeepLinkBlock(e.BotUsername, p.FeedPostID, ""),
		}, "\n")
		return deliverChat(ctx, e, *recipient.TelegramID, msg)
	})
}

// RunNotifyFeedPostMentions handles notify_feed_post_mentions.
func RunNotifyFeedPostMentions(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID          string `json:"actor_user_id"`
		FeedPostID           int    `json:"feed_post_id"`
		RecipientUserIDsJSON string `json:"recipient_user_ids_json"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	return runForRecipientsJSON(ctx, e, actorID, p.RecipientUserIDsJSON, func(ctx context.Context, e Env, actorID, recipientID uuid.UUID) error {
		return notifyFeedPostMention(ctx, e, actorID, p.FeedPostID, recipientID)
	})
}

func notifyFeedPostMention(ctx context.Context, e Env, actorID uuid.UUID, postID int, recipientID uuid.UUID) error {
	if recipientID == actorID {
		return nil
	}
	var owner uuid.UUID
	var body string
	err := e.Pool.QueryRow(ctx, `SELECT user_id, body FROM feed_post WHERE id = $1`, postID).Scan(&owner, &body)
	if isNotFound(err) || owner != actorID {
		return nil
	}
	if err != nil {
		return err
	}
	recipient, err := loadUser(ctx, e, recipientID)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	actor, _ := loadUser(ctx, e, actorID)
	snip := snippetText(body, 160)
	snipLine := "📝 <i>(без текста)</i>"
	if snip != "" {
		snipLine = "📝 <i>«" + html.EscapeString(snip) + "»</i>"
	}
	msg := strings.Join([]string{
		"📣 Вас упомянули в посте ленты", "",
		"👤 <b>" + actorHTML(actor) + "</b>",
		snipLine, "",
		tg.HTMLFeedPostDeepLinkBlock(e.BotUsername, postID, ""),
	}, "\n")
	return deliverChat(ctx, e, *recipient.TelegramID, msg)
}

// RunNotifyMovieCardCommentMentions handles notify_movie_card_comment_mentions.
func RunNotifyMovieCardCommentMentions(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID          string `json:"actor_user_id"`
		CardID               int    `json:"card_id"`
		CommentID            int    `json:"comment_id"`
		RecipientUserIDsJSON string `json:"recipient_user_ids_json"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	return runForRecipientsJSON(ctx, e, actorID, p.RecipientUserIDsJSON, func(ctx context.Context, e Env, actorID, recipientID uuid.UUID) error {
		return notifyCardCommentMention(ctx, e, actorID, p.CardID, p.CommentID, recipientID)
	})
}

func notifyCardCommentMention(ctx context.Context, e Env, actorID uuid.UUID, cardID, commentID int, recipientID uuid.UUID) error {
	if recipientID == actorID {
		return nil
	}
	var author uuid.UUID
	var card int
	var text string
	err := e.Pool.QueryRow(ctx, `SELECT user_id, card_id, text FROM card_comment WHERE id = $1`, commentID).
		Scan(&author, &card, &text)
	if isNotFound(err) || author != actorID || card != cardID {
		return nil
	}
	if err != nil {
		return err
	}
	recipient, err := loadUser(ctx, e, recipientID)
	if err != nil || recipient.TelegramID == nil {
		return err
	}
	actor, _ := loadUser(ctx, e, actorID)
	var director *string
	var countries []byte
	_ = e.Pool.QueryRow(ctx, `
SELECT f.primary_director_name, f.countries FROM film f JOIN user_card uc ON uc.film_id = f.id WHERE uc.id = $1`, cardID).
		Scan(&director, &countries)
	meta := formatFilmMetaHTMLLine(director, countries)
	lines := []string{"📣 Вас упомянули в комментарии к карточке"}
	if meta != "" {
		lines = append(lines, "", meta)
	}
	snip := snippetText(text, 160)
	snipLine := "📝 <i>(без текста)</i>"
	if snip != "" {
		snipLine = "📝 <i>«" + html.EscapeString(snip) + "»</i>"
	}
	lines = append(lines, "", "👤 <b>"+actorHTML(actor)+"</b>", snipLine, "",
		tg.HTMLCardDeepLinkBlock(e.BotUsername, cardID, ""))
	return deliverChat(ctx, e, *recipient.TelegramID, strings.Join(lines, "\n"))
}

// RunNotifyFeedPostCommentMentions handles notify_feed_post_comment_mentions.
func RunNotifyFeedPostCommentMentions(ctx context.Context, e Env, payload []byte) error {
	var p struct {
		ActorUserID          string `json:"actor_user_id"`
		FeedPostID           int    `json:"feed_post_id"`
		CommentID            int    `json:"comment_id"`
		RecipientUserIDsJSON string `json:"recipient_user_ids_json"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	actorID, err := uuid.Parse(p.ActorUserID)
	if err != nil {
		return nil
	}
	return runForRecipientsJSON(ctx, e, actorID, p.RecipientUserIDsJSON, func(ctx context.Context, e Env, actorID, recipientID uuid.UUID) error {
		if recipientID == actorID {
			return nil
		}
		var author uuid.UUID
		var postID int
		var text string
		err := e.Pool.QueryRow(ctx, `SELECT user_id, feed_post_id, text FROM feed_post_comment WHERE id = $1`, p.CommentID).
			Scan(&author, &postID, &text)
		if isNotFound(err) || author != actorID || postID != p.FeedPostID {
			return nil
		}
		if err != nil {
			return err
		}
		recipient, err := loadUser(ctx, e, recipientID)
		if err != nil || recipient.TelegramID == nil {
			return err
		}
		actor, _ := loadUser(ctx, e, actorID)
		snip := snippetText(text, 160)
		snipLine := "📝 <i>(без текста)</i>"
		if snip != "" {
			snipLine = "📝 <i>«" + html.EscapeString(snip) + "»</i>"
		}
		msg := strings.Join([]string{
			"📣 Вас упомянули в комментарии к посту", "",
			"👤 <b>" + actorHTML(actor) + "</b>",
			snipLine, "",
			tg.HTMLFeedPostDeepLinkBlock(e.BotUsername, p.FeedPostID, ""),
		}, "\n")
		return deliverChat(ctx, e, *recipient.TelegramID, msg)
	})
}
