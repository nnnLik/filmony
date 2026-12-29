package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/achievements"
	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/feed/globalhead"
	"github.com/filmony/filmony/backend-go/internal/feedposts"
	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/medianews"
	mentionparse "github.com/filmony/filmony/backend-go/internal/mentions"
	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
	profiledomain "github.com/filmony/filmony/backend-go/internal/profile"
	"github.com/filmony/filmony/backend-go/internal/reactions"
	"github.com/filmony/filmony/backend-go/internal/telegram"
	"github.com/filmony/filmony/backend-go/internal/user"
	"github.com/filmony/filmony/backend-go/internal/watchlist"
)

func (d *Deps) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     d.Auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   d.IsProd,
		SameSite: d.sessionCookieSameSite(),
	})
	w.Header().Set("Cache-Control", "no-store")
	apijson.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d *Deps) handleAuthTelegram(w http.ResponseWriter, r *http.Request) {
	var body struct {
		InitData      string `json:"initData"`
		InitDataSnake string `json:"init_data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	initData := strings.TrimSpace(body.InitData)
	if initData == "" {
		initData = strings.TrimSpace(body.InitDataSnake)
	}
	tu, err := auth.VerifyTelegramInitData(d.TelegramBotToken, initData, 900)
	if err != nil {
		apijson.DetailError(w, http.StatusUnauthorized, "invalid init data")
		return
	}
	d.finishTelegramAuth(w, r, tu)
}

func (d *Deps) handleAuthTelegramWidget(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	fields := map[string]string{}
	for _, k := range []string{"id", "auth_date", "hash", "first_name", "last_name", "username", "photo_url"} {
		switch v := body[k].(type) {
		case string:
			fields[k] = v
		case float64:
			fields[k] = strconv.FormatInt(int64(v), 10)
		}
	}
	uid, _ := strconv.ParseInt(fields["id"], 10, 64)
	ad, _ := strconv.ParseInt(fields["auth_date"], 10, 64)
	tu, err := auth.VerifyTelegramLoginWidget(d.TelegramBotToken, uid, ad, fields["hash"], strField(fields, "first_name"), strField(fields, "last_name"), strField(fields, "username"), strField(fields, "photo_url"), 86400)
	if err != nil {
		apijson.DetailError(w, http.StatusUnauthorized, "invalid telegram login widget data")
		return
	}
	d.finishTelegramAuth(w, r, tu)
}

func strField(m map[string]string, k string) *string {
	v := m[k]
	if v == "" {
		return nil
	}
	return &v
}

func (d *Deps) finishTelegramAuth(w http.ResponseWriter, r *http.Request, tu auth.TelegramProfile) {
	if d.DB == nil || d.DB.Pool == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	ctx := r.Context()
	var id uuid.UUID
	err := d.DB.QueryRow(ctx, `SELECT id FROM "user" WHERE telegram_user_id = $1`, tu.TelegramUserID).Scan(&id)
	if err == nil {
		tok, err := auth.IssueSessionJWT(d.Auth.JWTSecret, id, d.sessionMaxAgeSeconds())
		if err != nil {
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return
		}
		d.setSessionCookie(w, tok)
		prof, _ := user.GetByID(ctx, d.DB.Queries, id)
		apijson.Write(w, http.StatusOK, memberAuth(tok, prof))
		return
	}
	gateID := uuid.New()
	err = d.DB.QueryRow(ctx, `
INSERT INTO gate_access_request (id, telegram_user_id, username, first_name, last_name, photo_url, language_code)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT (telegram_user_id) DO UPDATE SET
  username = EXCLUDED.username,
  first_name = EXCLUDED.first_name,
  last_name = EXCLUDED.last_name,
  photo_url = EXCLUDED.photo_url,
  language_code = EXCLUDED.language_code,
  updated_at = now()
RETURNING id`, gateID, tu.TelegramUserID, tu.Username, tu.FirstName, tu.LastName, tu.PhotoURL, tu.LanguageCode).Scan(&gateID)
	if err != nil {
		d.Logger.Error("gate upsert", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	tok, err := auth.IssueGateSessionJWT(d.Auth.JWTSecret, gateID, d.sessionMaxAgeSeconds())
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	d.setSessionCookie(w, tok)
	apijson.Write(w, http.StatusOK, map[string]any{
		"account_kind":     "gate_pending",
		"access_token":     tok,
		"id":               nil,
		"gate_request_id":  gateID,
		"telegram_user_id": tu.TelegramUserID,
		"username":         tu.Username,
		"first_name":       tu.FirstName,
		"last_name":        tu.LastName,
		"photo_url":        tu.PhotoURL,
		"language_code":    tu.LanguageCode,
	})
}

func memberAuth(tok string, p user.Profile) map[string]any {
	return map[string]any{
		"account_kind":     "member",
		"access_token":     tok,
		"id":               p.ID,
		"gate_request_id":  nil,
		"telegram_user_id": p.TelegramUserID,
		"username":         p.Username,
		"first_name":       p.FirstName,
		"last_name":        p.LastName,
		"photo_url":        p.PhotoURL,
		"language_code":    p.LanguageCode,
	}
}

func (d *Deps) sessionMaxAgeSeconds() int64 {
	if d.Auth.SessionMaxAgeSeconds > 0 {
		return d.Auth.SessionMaxAgeSeconds
	}
	return 60 * 60 * 24 * 7
}

func (d *Deps) setSessionCookie(w http.ResponseWriter, token string) {
	maxAge := int(d.sessionMaxAgeSeconds())
	http.SetCookie(w, &http.Cookie{
		Name:     d.Auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   d.IsProd,
		SameSite: d.sessionCookieSameSite(),
	})
	w.Header().Set("Cache-Control", "no-store")
}

// sessionCookieSameSite mirrors Python auth: cross-origin SPA+API in prod uses None+Secure.
func (d *Deps) sessionCookieSameSite() http.SameSite {
	if d.IsProd {
		return http.SameSiteNoneMode
	}
	return http.SameSiteLaxMode
}

func (d *Deps) handleGateRequestCool(w http.ResponseWriter, r *http.Request) {
	raw := d.Auth.TokenFromRequest(r)
	gateID, err := auth.DecodeGateSessionJWT(d.Auth.JWTSecret, raw)
	if err != nil {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	tag, err := d.DB.Exec(r.Context(), `
UPDATE gate_access_request SET cool_requested_at = now(), updated_at = now() WHERE id = $1`, gateID)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "gate request not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleApproveGateRequest(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	_ = profile
	gateID, err := uuid.Parse(chi.URLParam(r, "gate_request_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid id")
		return
	}
	var tg int64
	var username, first, last, photo, lang *string
	err = d.DB.QueryRow(r.Context(), `
SELECT telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM gate_access_request WHERE id = $1`, gateID).Scan(&tg, &username, &first, &last, &photo, &lang)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "gate request not found")
		return
	}
	id := uuid.New()
	slug := fmt.Sprintf("u%d", tg)
	_, err = d.DB.Exec(r.Context(), `
INSERT INTO "user" (id, telegram_user_id, profile_slug, username, first_name, last_name, photo_url, language_code)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (telegram_user_id) DO NOTHING`, id, tg, slug, username, first, last, photo, lang)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	_, _ = d.DB.Exec(r.Context(), `DELETE FROM gate_access_request WHERE id = $1`, gateID)
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) bumpFeed(r *http.Request) {
	if d.FeedHead == nil {
		return
	}
	d.FeedHead.Bump(r.Context())
}

func (d *Deps) handleNotificationsPing(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	apijson.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d *Deps) handleStreaksBatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{"items": []any{}})
}

func (d *Deps) handlePatchDeveloperMode(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	_, err := d.DB.Exec(r.Context(), `UPDATE "user" SET developer_mode = $2 WHERE id = $1`, profile.ID, body.Enabled)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]bool{"enabled": body.Enabled})
}

func (d *Deps) handleSetReaction(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		TargetKind     string `json:"target_kind"`
		TargetID       int    `json:"target_id"`
		ReactionTypeID int    `json:"reaction_type_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.TargetKind == "" || body.TargetID < 1 || body.ReactionTypeID < 1 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	tag, err := d.DB.Exec(r.Context(), `
DELETE FROM user_reaction
WHERE user_id = $1 AND target_kind = $2 AND target_id = $3 AND reaction_type_id = $4`,
		profile.ID, body.TargetKind, body.TargetID, body.ReactionTypeID)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	active := false
	if tag.RowsAffected() == 0 {
		_, err = d.DB.Exec(r.Context(), `
INSERT INTO user_reaction (user_id, reaction_type_id, target_kind, target_id)
VALUES ($1,$2,$3,$4)`, profile.ID, body.ReactionTypeID, body.TargetKind, body.TargetID)
		if err != nil {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid reaction")
			return
		}
		active = true
	}
	if active && d.Jobs != nil {
		d.enqueue(r.Context(), jobs.TypeTelegramNotifyReactionAdded, map[string]any{
			"actor_user_id":    profile.ID.String(),
			"target_kind":      body.TargetKind,
			"target_id":        body.TargetID,
			"reaction_type_id": body.ReactionTypeID,
		})
	}
	sums, err := reactions.Load(r.Context(), d.DB.Pool, profile.ID, body.TargetKind, []int{body.TargetID})
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{
		"target_kind": body.TargetKind,
		"target_id":   body.TargetID,
		"reactions":   sums[body.TargetID],
		"active":      active,
	})
}

func (d *Deps) handleCreateFeedPost(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Body == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	mentionIDs, mentionErr := mentionparse.RecipientUserIDs(r.Context(), d.DB.Pool, profile.ID, body.Body)
	if mentionErr != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, mentionErr.Error())
		return
	}
	var id int
	err := d.DB.QueryRow(r.Context(), `
INSERT INTO feed_post (user_id, body) VALUES ($1,$2) RETURNING id`, profile.ID, body.Body).Scan(&id)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	d.bumpFeed(r)
	ctx := r.Context()
	mentionExclude := map[uuid.UUID]struct{}{}
	if len(mentionIDs) > 0 {
		for _, uid := range mentionIDs {
			mentionExclude[uid] = struct{}{}
		}
		d.enqueue(ctx, jobs.TypeTelegramNotifyFeedPostMentions, map[string]any{
			"actor_user_id":           profile.ID.String(),
			"feed_post_id":            id,
			"recipient_user_ids_json": recipientUserIDsJSON(mentionIDs),
		})
	}
	if followers := excludeUserIDs(d.listFollowerIDs(ctx, profile.ID), mentionExclude); len(followers) > 0 {
		d.enqueue(ctx, jobs.TypeTelegramNotifyFollowersNewFeedPost, map[string]any{
			"actor_user_id":           profile.ID.String(),
			"feed_post_id":            id,
			"recipient_user_ids_json": recipientUserIDsJSON(followers),
		})
	}
	apijson.Write(w, http.StatusOK, map[string]any{"id": id})
}

func (d *Deps) handlePatchFeedPost(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	postID, _ := strconv.Atoi(chi.URLParam(r, "post_id"))
	var body struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	ctx := r.Context()
	tag, err := d.DB.Exec(ctx, `UPDATE feed_post SET body = $3 WHERE id = $1 AND user_id = $2`, postID, profile.ID, body.Body)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	item, err := feedposts.GetFeedItem(ctx, d.DB.Pool, postID, profile.ID)
	if err != nil {
		if errors.Is(err, feedposts.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		d.Logger.Error("feed post update load", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "post updated but load failed")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handleDeleteFeedPost(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	postID, _ := strconv.Atoi(chi.URLParam(r, "post_id"))
	tag, err := d.DB.Exec(r.Context(), `DELETE FROM feed_post WHERE id = $1 AND user_id = $2`, postID, profile.ID)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleDeleteCard(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	cardID, _ := strconv.Atoi(chi.URLParam(r, "card_id"))
	ctx := r.Context()
	var filmID *int
	_ = d.DB.QueryRow(ctx, `SELECT film_id FROM user_card WHERE id = $1 AND user_id = $2`, cardID, profile.ID).Scan(&filmID)
	tag, err := d.DB.Exec(ctx, `DELETE FROM user_card WHERE id = $1 AND user_id = $2`, cardID, profile.ID)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	d.afterMeaningfulRatedCardChange(ctx, profile.ID, filmID)
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleCreateCardComment(w http.ResponseWriter, r *http.Request) {
	d.insertComment(w, r, "card_comment", "card_id", chi.URLParam(r, "card_id"))
}

func (d *Deps) handleCreateFeedPostComment(w http.ResponseWriter, r *http.Request) {
	d.insertComment(w, r, "feed_post_comment", "feed_post_id", chi.URLParam(r, "post_id"))
}

func (d *Deps) insertComment(w http.ResponseWriter, r *http.Request, table, _fk, rawID string) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	parent, _ := strconv.Atoi(rawID)
	var body struct {
		Text            string `json:"text"`
		ParentCommentID *int   `json:"parent_comment_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Text == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if _, err := mentionparse.RecipientUserIDs(r.Context(), d.DB.Pool, profile.ID, body.Text); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	var id int
	ctx := r.Context()
	if table == "card_comment" {
		if body.ParentCommentID == nil {
			err := d.DB.QueryRow(ctx, `
INSERT INTO card_comment (user_id, card_id, text) VALUES ($1,$2,$3) RETURNING id`,
				profile.ID, parent, body.Text).Scan(&id)
			if err != nil {
				apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid comment")
				return
			}
			d.enqueue(ctx, jobs.TypeTelegramNotifyMovieCardRootComment, map[string]any{
				"actor_user_id": profile.ID.String(),
				"card_id":       parent,
				"comment_text":  body.Text,
			})
		} else {
			err := d.DB.QueryRow(ctx, `
INSERT INTO card_comment (user_id, card_id, parent_comment_id, text) VALUES ($1,$2,$3,$4) RETURNING id`,
				profile.ID, parent, *body.ParentCommentID, body.Text).Scan(&id)
			if err != nil {
				apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid comment")
				return
			}
			d.enqueue(ctx, jobs.TypeTelegramNotifyCommentReply, map[string]any{
				"actor_user_id":     profile.ID.String(),
				"card_id":           parent,
				"parent_comment_id": *body.ParentCommentID,
				"reply_text":        body.Text,
			})
		}
		if mentionIDs, err := mentionparse.RecipientUserIDs(ctx, d.DB.Pool, profile.ID, body.Text); err == nil && len(mentionIDs) > 0 {
			d.enqueue(ctx, jobs.TypeTelegramNotifyMovieCardCommentMentions, map[string]any{
				"actor_user_id":           profile.ID.String(),
				"card_id":                 parent,
				"comment_id":              id,
				"recipient_user_ids_json": recipientUserIDsJSON(mentionIDs),
			})
		}
	} else {
		if body.ParentCommentID == nil {
			err := d.DB.QueryRow(ctx, `
INSERT INTO feed_post_comment (user_id, feed_post_id, text) VALUES ($1,$2,$3) RETURNING id`,
				profile.ID, parent, body.Text).Scan(&id)
			if err != nil {
				apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid comment")
				return
			}
			d.enqueue(ctx, jobs.TypeTelegramNotifyFeedPostRootComment, map[string]any{
				"actor_user_id": profile.ID.String(),
				"feed_post_id":  parent,
				"comment_text":  body.Text,
			})
		} else {
			err := d.DB.QueryRow(ctx, `
INSERT INTO feed_post_comment (user_id, feed_post_id, parent_comment_id, text) VALUES ($1,$2,$3,$4) RETURNING id`,
				profile.ID, parent, *body.ParentCommentID, body.Text).Scan(&id)
			if err != nil {
				apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid comment")
				return
			}
			d.enqueue(ctx, jobs.TypeTelegramNotifyFeedPostCommentReply, map[string]any{
				"actor_user_id":     profile.ID.String(),
				"feed_post_id":      parent,
				"parent_comment_id": *body.ParentCommentID,
				"reply_text":        body.Text,
			})
		}
		if mentionIDs, err := mentionparse.RecipientUserIDs(ctx, d.DB.Pool, profile.ID, body.Text); err == nil && len(mentionIDs) > 0 {
			d.enqueue(ctx, jobs.TypeTelegramNotifyFeedPostCommentMentions, map[string]any{
				"actor_user_id":           profile.ID.String(),
				"feed_post_id":            parent,
				"comment_id":              id,
				"recipient_user_ids_json": recipientUserIDsJSON(mentionIDs),
			})
		}
	}
	if table == "card_comment" {
		item, err := cards.GetCommentByID(ctx, d.DB.Pool, d.DB.Queries, profile.ID, id)
		if err != nil {
			apijson.DetailError(w, http.StatusInternalServerError, "comment created but load failed")
			return
		}
		apijson.Write(w, http.StatusOK, item)
		return
	}
	item, err := feedposts.GetCommentByID(ctx, d.DB.Pool, profile.ID, id)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "comment created but load failed")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handlePatchCardComment(w http.ResponseWriter, r *http.Request) {
	d.patchComment(w, r, "card_comment")
}

func (d *Deps) handlePatchFeedPostComment(w http.ResponseWriter, r *http.Request) {
	d.patchComment(w, r, "feed_post_comment")
}

func (d *Deps) patchComment(w http.ResponseWriter, r *http.Request, table string) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "comment_id"))
	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	ctx := r.Context()
	q := fmt.Sprintf(`UPDATE %s SET text = $3 WHERE id = $1 AND user_id = $2`, table)
	tag, err := d.DB.Exec(ctx, q, id, profile.ID, body.Text)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	if table == "card_comment" {
		item, err := cards.GetCommentByID(ctx, d.DB.Pool, d.DB.Queries, profile.ID, id)
		if err != nil {
			apijson.DetailError(w, http.StatusInternalServerError, "comment updated but load failed")
			return
		}
		apijson.Write(w, http.StatusOK, item)
		return
	}
	if table == "media_news_comment" {
		item, err := medianews.GetCommentByID(ctx, d.DB.Pool, profile.ID, id)
		if err != nil {
			apijson.DetailError(w, http.StatusInternalServerError, "comment updated but load failed")
			return
		}
		apijson.Write(w, http.StatusOK, item)
		return
	}
	item, err := feedposts.GetCommentByID(ctx, d.DB.Pool, profile.ID, id)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "comment updated but load failed")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handleDeleteCardComment(w http.ResponseWriter, r *http.Request) {
	d.deleteOwned(w, r, "card_comment", "comment_id")
}

func (d *Deps) handleDeleteFeedPostComment(w http.ResponseWriter, r *http.Request) {
	d.deleteOwned(w, r, "feed_post_comment", "comment_id")
}

func (d *Deps) handleCreateMediaNewsComment(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	clusterID, err := strconv.Atoi(chi.URLParam(r, "cluster_id"))
	if err != nil || clusterID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "media news not found")
		return
	}
	var body struct {
		Text            string `json:"text"`
		ParentCommentID *int   `json:"parent_comment_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Text == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if _, err := mentionparse.RecipientUserIDs(r.Context(), d.DB.Pool, profile.ID, body.Text); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	ctx := r.Context()
	var exists int
	err = d.DB.QueryRow(ctx, `SELECT id FROM media_news_cluster WHERE id = $1`, clusterID).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		apijson.DetailError(w, http.StatusNotFound, "media news not found")
		return
	}
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if body.ParentCommentID != nil {
		var pid int
		err := d.DB.QueryRow(ctx, `SELECT media_news_id FROM media_news_comment WHERE id = $1`, *body.ParentCommentID).Scan(&pid)
		if errors.Is(err, pgx.ErrNoRows) || pid != clusterID {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid comment")
			return
		}
		if err != nil {
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	var id int
	if body.ParentCommentID == nil {
		err = d.DB.QueryRow(ctx, `
INSERT INTO media_news_comment (user_id, media_news_id, text) VALUES ($1,$2,$3) RETURNING id`,
			profile.ID, clusterID, body.Text).Scan(&id)
	} else {
		err = d.DB.QueryRow(ctx, `
INSERT INTO media_news_comment (user_id, media_news_id, parent_comment_id, text) VALUES ($1,$2,$3,$4) RETURNING id`,
			profile.ID, clusterID, *body.ParentCommentID, body.Text).Scan(&id)
	}
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid comment")
		return
	}
	item, err := medianews.GetCommentByID(ctx, d.DB.Pool, profile.ID, id)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "comment created but load failed")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handlePatchMediaNewsComment(w http.ResponseWriter, r *http.Request) {
	d.patchComment(w, r, "media_news_comment")
}

func (d *Deps) handleDeleteMediaNewsComment(w http.ResponseWriter, r *http.Request) {
	d.deleteOwned(w, r, "media_news_comment", "comment_id")
}

func (d *Deps) deleteOwned(w http.ResponseWriter, r *http.Request, table, param string) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, param))
	q := fmt.Sprintf(`DELETE FROM %s WHERE id = $1 AND user_id = $2`, table)
	tag, err := d.DB.Exec(r.Context(), q, id, profile.ID)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handlePatchProfile(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	dec := json.NewDecoder(r.Body)
	var raw map[string]json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	var displayName *string
	if v, ok := raw["display_name"]; ok {
		if err := json.Unmarshal(v, &displayName); err != nil {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid display_name")
			return
		}
	}
	if displayName != nil {
		_, err := d.DB.Exec(r.Context(), `
UPDATE "user" SET display_name = COALESCE($2, display_name), updated_at = now()
WHERE id = $1`, profile.ID, displayName)
		if err != nil {
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	apijson.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (d *Deps) handleDeleteAvatar(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	_, _ = d.DB.Exec(r.Context(), `UPDATE "user" SET photo_url = NULL WHERE id = $1`, profile.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleCreateCardCategory(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	item, err := profiledomain.CreateCardCategory(r.Context(), d.DB.Pool, profile.ID, body.Name)
	if err != nil {
		if errors.Is(err, profiledomain.ErrInvalidCategory) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid category name")
			return
		}
		if errors.Is(err, profiledomain.ErrDuplicateCategory) {
			apijson.DetailError(w, http.StatusConflict, "category exists")
			return
		}
		d.Logger.Error("create card category", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handleRenameCardCategory(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "category_id"))
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	item, err := profiledomain.RenameCardCategory(r.Context(), d.DB.Pool, profile.ID, id, body.Name)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			apijson.DetailError(w, http.StatusNotFound, "not found")
		case errors.Is(err, profiledomain.ErrDuplicateCategory):
			apijson.DetailError(w, http.StatusConflict, "category exists")
		case errors.Is(err, profiledomain.ErrInvalidCategory):
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		default:
			d.Logger.Error("rename card category", "err", err)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handleMonthlyRecapVisibility(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	year, err := strconv.Atoi(chi.URLParam(r, "year"))
	if err != nil || year < 2000 || year > 2100 {
		apijson.DetailError(w, http.StatusNotFound, "recap not found")
		return
	}
	month, err := strconv.Atoi(chi.URLParam(r, "month"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "recap not found")
		return
	}
	var body struct {
		Hidden bool `json:"hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if !d.requireDB(w) {
		return
	}
	err = monthlyrecap.SetHidden(r.Context(), d.DB.Pool, profile.ID, year, month, body.Hidden)
	if err != nil {
		if errors.Is(err, monthlyrecap.ErrInvalidMonth) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid month")
			return
		}
		if errors.Is(err, monthlyrecap.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "recap not found")
			return
		}
		d.respondInternalError(w, r, "monthly recap visibility", err, "monthly_recap")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleYearRecapVisibility(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	year, _ := strconv.Atoi(chi.URLParam(r, "year"))
	var body struct {
		Hidden bool `json:"hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	tag, err := d.DB.Exec(r.Context(), `
UPDATE year_recap_snapshot SET is_hidden = $3 WHERE user_id = $1 AND year = $2`, profile.ID, year, body.Hidden)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleExportCardsCSV(w http.ResponseWriter, r *http.Request) {
	current, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var profileSlug string
	if err := d.DB.Pool.QueryRow(r.Context(), `SELECT profile_slug FROM "user" WHERE id = $1`, current.ID).Scan(&profileSlug); err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	err := profiledomain.ExportMyUserCardsCSVToTelegram(
		r.Context(),
		d.DB.Pool,
		current.ID,
		current.TelegramUserID,
		profileSlug,
		d.TelegramBotToken,
	)
	if err != nil {
		if errors.Is(err, telegram.ErrChatUnavailable) {
			apijson.DetailObject(w, http.StatusUnprocessableEntity, map[string]any{
				"code":         "telegram_chat_unavailable",
				"message":      "Чтобы получать уведомления, откройте бота в Telegram и нажмите «Start» / «Запустить», затем попробуйте снова.",
				"bot_username": strings.TrimPrefix(strings.TrimSpace(d.TelegramBotUsername), "@"),
			})
			return
		}
		if errors.Is(err, telegram.ErrDeliveryFailed) {
			apijson.DetailObject(w, http.StatusBadGateway, map[string]any{
				"code":    "telegram_delivery_failed",
				"message": "Не удалось связаться с Telegram. Попробуйте позже.",
			})
			return
		}
		d.Logger.Error("export cards csv", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]string{"status": "sent"})
}

func (d *Deps) handleSetAchievementPins(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleCreateCard(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		FilmID          *int     `json:"film_id"`
		CatalogItemID   *int     `json:"catalog_item_id"`
		Provider        string   `json:"provider"`
		ExternalID      *string  `json:"external_id"`
		DisplayTitle    *string  `json:"display_title"`
		DisplayCoverURL *string  `json:"display_cover_url"`
		DisplaySummary  *string  `json:"display_summary"`
		Rating          float64  `json:"rating"`
		Company         string   `json:"company"`
		MoodBefore      string   `json:"mood_before"`
		MoodAfter       string   `json:"mood_after"`
		WatchNote       string   `json:"watch_note"`
		CategoryID      *int     `json:"category_id"`
		CustomTags      []string `json:"custom_tags"`
		Genres          []string `json:"genres"`
		SourceURL       *string  `json:"source_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Rating < 1 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "rating is required")
		return
	}
	if _, err := cards.NormalizeCustomTags(body.CustomTags); err != nil {
		if errors.Is(err, cards.ErrInvalidCustomTag) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid custom_tags")
		return
	}
	ctx := r.Context()
	var catalogID int
	var externalID string
	var filmID *int
	provider := body.Provider
	if provider == "" {
		provider = "kinopoisk"
	}
	switch {
	case body.FilmID != nil:
		filmID = body.FilmID
		err := d.DB.QueryRow(ctx, `SELECT id, external_id FROM catalog_item WHERE film_id = $1 LIMIT 1`, *body.FilmID).Scan(&catalogID, &externalID)
		if err != nil {
			apijson.DetailError(w, http.StatusNotFound, "film not found")
			return
		}
	case body.CatalogItemID != nil:
		catalogID = *body.CatalogItemID
		err := d.DB.QueryRow(ctx, `SELECT film_id, external_id, provider FROM catalog_item WHERE id = $1`, catalogID).Scan(&filmID, &externalID, &provider)
		if err != nil {
			apijson.DetailError(w, http.StatusNotFound, "catalog item not found")
			return
		}
	case body.ExternalID != nil && *body.ExternalID != "":
		externalID = *body.ExternalID
		_ = d.DB.QueryRow(ctx, `SELECT id, film_id FROM catalog_item WHERE provider = $1 AND external_id = $2`, provider, externalID).Scan(&catalogID, &filmID)
	default:
		if body.DisplayTitle == nil || *body.DisplayTitle == "" {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "display_title is required")
			return
		}
		provider = "no_provider"
	}
	displayCover := trimmedStringPtr(body.DisplayCoverURL)
	if displayCover == nil && catalogID > 0 {
		bg, bgErr := catalog.GameBackgroundImageForCatalogItem(ctx, d.DB.Pool, catalogID)
		if bgErr != nil {
			d.Logger.Error("game cover for catalog item", "catalog_item_id", catalogID, "err", bgErr)
		} else {
			displayCover = bg
		}
	}
	displaySummary := trimmedStringPtr(body.DisplaySummary)
	sourceURL := trimmedStringPtr(body.SourceURL)
	if err := cards.ApplyFilmGenresFromCreate(ctx, d.DB.Pool, filmID, body.Genres); err != nil {
		d.Logger.Error("apply film genres on create", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	catID, catErr := profiledomain.ResolveCategoryIDForOwner(ctx, d.DB.Pool, profile.ID, body.CategoryID)
	if catErr != nil {
		if errors.Is(catErr, profiledomain.ErrCategoryNotOwned) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid category_id")
			return
		}
		d.Logger.Error("resolve card category", "err", catErr)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	var cardID int
	var catalogArg any
	if catalogID > 0 {
		catalogArg = catalogID
	}
	completedAt := time.Now().UTC()
	var plannedID int
	var plannedErr error
	if filmID != nil && catalogID > 0 {
		plannedErr = d.DB.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND (film_id = $2 OR catalog_item_id = $3)
ORDER BY CASE WHEN film_id = $2 THEN 0 ELSE 1 END
LIMIT 1`, profile.ID, *filmID, catalogID).Scan(&plannedID)
	} else if filmID != nil {
		plannedErr = d.DB.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND film_id = $2`, profile.ID, *filmID).Scan(&plannedID)
	} else if catalogID > 0 {
		plannedErr = d.DB.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND catalog_item_id = $2`, profile.ID, catalogID).Scan(&plannedID)
	} else {
		plannedErr = pgx.ErrNoRows
	}
	var err error
	if plannedErr == nil {
		err = d.DB.QueryRow(ctx, `
UPDATE user_card SET
  is_planned = FALSE,
  rating = $2,
  company = $3,
  mood_before = $4,
  mood_after = $5,
  watch_note = $6,
  user_card_category_id = $7,
  completed_at = $8,
  updated_at = $8,
  film_id = COALESCE(film_id, $9),
  catalog_item_id = COALESCE(catalog_item_id, $10),
  provider = COALESCE(NULLIF(provider, ''), $11),
  external_id = COALESCE(external_id, $12),
  display_title = COALESCE($13, display_title),
  display_cover_url = COALESCE($14, display_cover_url),
  display_summary = COALESCE($15, display_summary),
  source_url = COALESCE($16, source_url)
WHERE id = $1
RETURNING id`,
			plannedID, body.Rating, body.Company, body.MoodBefore, body.MoodAfter, body.WatchNote, catID, completedAt, filmID, catalogArg, provider, nullIfEmpty(externalID), body.DisplayTitle, nullStringPtr(displayCover), nullStringPtr(displaySummary), nullStringPtr(sourceURL)).Scan(&cardID)
	} else if errors.Is(plannedErr, pgx.ErrNoRows) {
		err = d.DB.QueryRow(ctx, `
INSERT INTO user_card (
  user_id, film_id, catalog_item_id, provider, user_card_category_id,
  rating, company, mood_before, mood_after, watch_note, external_id, display_title, display_cover_url, display_summary, source_url, is_planned, completed_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,false,$16)
RETURNING id`,
			profile.ID, filmID, catalogArg, provider, catID, body.Rating, body.Company, body.MoodBefore, body.MoodAfter, body.WatchNote, nullIfEmpty(externalID), body.DisplayTitle, nullStringPtr(displayCover), nullStringPtr(displaySummary), nullStringPtr(sourceURL), completedAt).Scan(&cardID)
	} else {
		d.Logger.Error("find planned card", "err", plannedErr)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err != nil {
		if isUserCardUniqueViolation(err) {
			if existingID, ok := d.existingRatedCardID(ctx, profile.ID, filmID, catalogID, provider, externalID); ok {
				cardID = existingID
				_ = d.mergeRatedCardOnCreateConflict(ctx, cardID, profile.ID, body.Rating, body.Company, body.MoodBefore, body.MoodAfter, body.WatchNote, catID, body.DisplayTitle, displayCover, displaySummary, sourceURL)
			} else {
				apijson.DetailError(w, http.StatusConflict, "card already exists")
				return
			}
		} else {
			apijson.DetailError(w, http.StatusConflict, "card already exists")
			return
		}
	}
	if err := d.replaceCardCustomTags(ctx, cardID, body.CustomTags); err != nil {
		if errors.Is(err, cards.ErrInvalidCustomTag) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		d.Logger.Error("replace card tags on create", "err", err, "card_id", cardID)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	d.bumpFeed(r)
	if followers := d.listFollowerIDs(ctx, profile.ID); len(followers) > 0 {
		d.enqueue(ctx, jobs.TypeTelegramNotifyFollowersNewUserCard, map[string]any{
			"actor_user_id":           profile.ID.String(),
			"card_id":                 cardID,
			"recipient_user_ids_json": recipientUserIDsJSON(followers),
		})
	}
	var unlocked []achievements.UnlockedAchievement
	if body.Rating >= 1 {
		var extPtr *string
		if externalID != "" {
			extPtr = &externalID
		}
		var catalogPtr *int
		if catalogID > 0 {
			catalogPtr = &catalogID
		}
		d.removeWatchlistAfterRatedCard(ctx, profile.ID, watchlist.RatedCardIdentity{
			FilmID:        filmID,
			CatalogItemID: catalogPtr,
			Provider:      provider,
			ExternalID:    extPtr,
		})
		unlocked = d.afterMeaningfulRatedCardChange(ctx, profile.ID, filmID)
	}
	_ = d.writeCardDetailOK(w, r, cardID, profile.ID, unlocked)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func trimmedStringPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func nullStringPtr(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func (d *Deps) handleDeleteWatchlist(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "entry_id"))
	tag, err := d.DB.Exec(r.Context(), `DELETE FROM watchlist_entry WHERE id = $1 AND user_id = $2`, id, profile.ID)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleDeleteWatchlistFilm(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	filmID, _ := strconv.Atoi(chi.URLParam(r, "film_id"))
	_, err := d.DB.Exec(r.Context(), `
DELETE FROM watchlist_entry we
WHERE we.user_id = $1
  AND (
    we.card_id IN (SELECT ci.id::text FROM catalog_item ci WHERE ci.film_id = $2)
    OR EXISTS (
      SELECT 1 FROM film f
      WHERE f.id = $2 AND we.card_id = 'kp:' || f.kinopoisk_id::text
    )
  )`, profile.ID, filmID)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Ensure globalhead import stays used if Bump signature changes.
var _ = globalhead.Broker{}
