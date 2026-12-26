package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/jobs"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
	profiledomain "github.com/filmony/filmony/backend-go/internal/profile"
	"github.com/filmony/filmony/backend-go/internal/tastequiz"
	"github.com/filmony/filmony/backend-go/internal/telegram"
	"github.com/filmony/filmony/backend-go/internal/watchlist"
)

func (d *Deps) handleUploadMedia(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	url, err := d.storeUpload(r, "uploads/"+profile.ID.String())
	if err != nil {
		apijson.DetailError(w, statusForStore(err), err.Error())
		return
	}
	apijson.Write(w, http.StatusOK, map[string]string{"url": url})
}

func (d *Deps) handleUploadAvatar(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	url, err := d.storeUpload(r, "avatars/"+profile.ID.String())
	if err != nil {
		apijson.DetailError(w, statusForStore(err), err.Error())
		return
	}
	_, _ = d.DB.Exec(r.Context(), `UPDATE "user" SET photo_url = $2 WHERE id = $1`, profile.ID, url)
	apijson.Write(w, http.StatusOK, map[string]string{"url": url})
}

func (d *Deps) handleUploadCardAudio(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	cardID, _ := strconv.Atoi(chi.URLParam(r, "card_id"))
	url, err := d.storeUpload(r, "user_media/movie_card_audio/"+profile.ID.String())
	if err != nil {
		apijson.DetailError(w, statusForStore(err), err.Error())
		return
	}
	tag, err := d.DB.Exec(r.Context(), `UPDATE user_card SET audio_url = $3 WHERE id = $1 AND user_id = $2`, cardID, profile.ID, url)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]string{"url": url})
}

func (d *Deps) storeUpload(r *http.Request, prefix string) (string, error) {
	cl := d.MediaClient()
	if cl == nil {
		return "", errNotConfigured
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		return "", errBadUpload
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		return "", errBadUpload
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 8<<20))
	if err != nil || len(data) == 0 {
		return "", errBadUpload
	}
	ext := ""
	if i := strings.LastIndex(hdr.Filename, "."); i >= 0 {
		ext = hdr.Filename[i:]
	}
	var buf [8]byte
	_, _ = rand.Read(buf[:])
	key := prefix + "/" + hex.EncodeToString(buf[:]) + ext
	return cl.PutObject(r.Context(), key, hdr.Header.Get("Content-Type"), data)
}

var (
	errNotConfigured = fmt.Errorf("media storage is not configured")
	errBadUpload     = fmt.Errorf("invalid upload")
)

func statusForStore(err error) int {
	if err == nil {
		return http.StatusOK
	}
	if strings.Contains(err.Error(), "not configured") {
		return http.StatusServiceUnavailable
	}
	if strings.Contains(err.Error(), "invalid") {
		return http.StatusBadRequest
	}
	return http.StatusBadGateway
}

func (d *Deps) handleShareAchievement(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	slug := chi.URLParam(r, "slug")
	var achID int
	var title string
	var rarity *float64
	err := d.DB.QueryRow(r.Context(), `SELECT id, title, rarity_percent FROM achievement WHERE slug = $1`, slug).Scan(&achID, &title, &rarity)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "achievement not found")
		return
	}
	var unlocked int
	_ = d.DB.QueryRow(r.Context(), `SELECT 1 FROM user_achievement WHERE user_id = $1 AND achievement_id = $2`, profile.ID, achID).Scan(&unlocked)
	if unlocked != 1 {
		apijson.DetailError(w, http.StatusBadRequest, "achievement not unlocked")
		return
	}
	var recent int
	_ = d.DB.QueryRow(r.Context(), `
SELECT 1 FROM feed_post WHERE user_id = $1 AND achievement_id = $2 AND created_at > now() - interval '24 hours'`, profile.ID, achID).Scan(&recent)
	if recent == 1 {
		apijson.DetailError(w, http.StatusConflict, "achievement already shared in the last 24 hours")
		return
	}
	body := "🏆 Получил ачивку «" + title + "»."
	if rarity != nil {
		body += fmt.Sprintf(" Её получили %.1f%% пользователей.", *rarity)
	}
	var postID int
	err = d.DB.QueryRow(r.Context(), `
INSERT INTO feed_post (user_id, body, achievement_id) VALUES ($1,$2,$3) RETURNING id`, profile.ID, body, achID).Scan(&postID)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	d.bumpFeed(r)
	apijson.Write(w, http.StatusOK, map[string]int{"feed_post_id": postID})
}

func (d *Deps) handleShareCard(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	cardID, _ := strconv.Atoi(chi.URLParam(r, "card_id"))
	var body struct {
		RecipientUserIDs []uuid.UUID `json:"recipient_user_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.RecipientUserIDs) == 0 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "recipients required")
		return
	}
	var owner uuid.UUID
	err := d.DB.QueryRow(r.Context(), `SELECT user_id FROM user_card WHERE id = $1`, cardID).Scan(&owner)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "card not found")
		return
	}
	if owner != profile.ID {
		apijson.DetailError(w, http.StatusForbidden, "forbidden")
		return
	}
	comment := ""
	if d.Jobs != nil {
		for _, rid := range body.RecipientUserIDs {
			d.enqueue(r.Context(), jobs.TypeTelegramDeliverSharedMovieCard, map[string]any{
				"actor_user_id":     profile.ID.String(),
				"card_id":           cardID,
				"recipient_user_id": rid.String(),
				"share_comment":     comment,
			})
		}
	}
	apijson.Write(w, http.StatusOK, map[string]any{"recipient_ids": body.RecipientUserIDs})
}

func (d *Deps) handlePatchCard(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	cardID, _ := strconv.Atoi(chi.URLParam(r, "card_id"))
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	ctx := r.Context()
	sets := []string{}
	args := []any{cardID, profile.ID}
	add := func(col string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if v, ok := body["rating"].(float64); ok {
		add("rating", v)
	}
	for _, key := range []string{"company", "mood_before", "mood_after", "watch_note", "display_title"} {
		if v, ok := body[key].(string); ok {
			add(key, v)
		}
	}
	if v, ok := body["display_cover_url"]; ok {
		if v == nil {
			add("display_cover_url", nil)
		} else if s, ok := v.(string); ok {
			add("display_cover_url", nullStringPtr(trimmedStringPtr(&s)))
		}
	}
	if v, ok := body["display_summary"]; ok {
		if v == nil {
			add("display_summary", nil)
		} else if s, ok := v.(string); ok {
			add("display_summary", nullStringPtr(trimmedStringPtr(&s)))
		}
	}
	if v, ok := body["category_id"].(float64); ok {
		cid := int(v)
		okOwned, err := profiledomain.CategoryOwnedByUser(ctx, d.DB.Pool, profile.ID, cid)
		if err != nil {
			d.Logger.Error("patch card category check", "err", err)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !okOwned {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid category_id")
			return
		}
		add("user_card_category_id", cid)
	}
	if v, ok := body["is_favorite"].(bool); ok {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("is_favorite = $%d", len(args)))
		if v {
			sets = append(sets, "favorite_marked_at = now()")
		} else {
			sets = append(sets, "favorite_marked_at = NULL")
		}
	}
	customTags, hasCustomTags, tagParseErr := parseCustomTagsField(body)
	if tagParseErr != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, tagParseErr.Error())
		return
	}
	if hasCustomTags {
		if _, err := cards.NormalizeCustomTags(customTags); err != nil {
			if errors.Is(err, cards.ErrInvalidCustomTag) {
				apijson.DetailError(w, http.StatusUnprocessableEntity, err.Error())
				return
			}
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid custom_tags")
			return
		}
	}
	if len(sets) > 0 {
		q := fmt.Sprintf(`UPDATE user_card SET %s, updated_at = now() WHERE id = $1 AND user_id = $2`, strings.Join(sets, ", "))
		tag, err := d.DB.Exec(ctx, q, args...)
		if err != nil || tag.RowsAffected() == 0 {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		gradTag, _ := d.DB.Exec(ctx, `
UPDATE user_card SET
  is_planned = FALSE,
  completed_at = COALESCE(completed_at, now()),
  updated_at = now()
WHERE id = $1 AND user_id = $2 AND rating >= 1
  AND (is_planned IS TRUE OR completed_at IS NULL)`, cardID, profile.ID)
		if gradTag.RowsAffected() > 0 {
			d.bumpFeed(r)
		}
		var filmID *int
		_ = d.DB.QueryRow(ctx, `SELECT film_id FROM user_card WHERE id = $1 AND user_id = $2`, cardID, profile.ID).Scan(&filmID)
		if rating, ok := body["rating"].(float64); ok && rating >= 1 {
			d.removeWatchlistForCardID(ctx, profile.ID, cardID)
		}
		d.afterMeaningfulRatedCardChange(r.Context(), profile.ID, filmID)
	}
	if hasCustomTags {
		var ownerID uuid.UUID
		if err := d.DB.QueryRow(ctx, `SELECT user_id FROM user_card WHERE id = $1`, cardID).Scan(&ownerID); err != nil || ownerID != profile.ID {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		if err := d.replaceCardCustomTags(ctx, cardID, customTags); err != nil {
			if errors.Is(err, cards.ErrInvalidCustomTag) {
				apijson.DetailError(w, http.StatusUnprocessableEntity, err.Error())
				return
			}
			d.Logger.Error("replace card tags on patch", "err", err, "card_id", cardID)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	detail, err := cards.GetDetail(ctx, d.DB.Pool, d.DB.Queries, cardID, profile.ID)
	if err != nil {
		if errors.Is(err, cards.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		d.Logger.Error("card patch load", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, detail)
}

func (d *Deps) handleDeleteCardAudio(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	cardID, _ := strconv.Atoi(chi.URLParam(r, "card_id"))
	_, _ = d.DB.Exec(r.Context(), `UPDATE user_card SET audio_url = NULL WHERE id = $1 AND user_id = $2`, cardID, profile.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleCardAudioTelegram(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	cardID, _ := strconv.Atoi(chi.URLParam(r, "card_id"))
	ctx := r.Context()
	var audioURL *string
	if err := d.DB.QueryRow(ctx, `SELECT audio_url FROM user_card WHERE id = $1 AND user_id = $2`, cardID, profile.ID).Scan(&audioURL); err != nil {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	if audioURL == nil || strings.TrimSpace(*audioURL) == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "audio is missing")
		return
	}
	key, okKey := cards.ObjectKeyFromAudioURL(*audioURL)
	if !okKey {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid audio url")
		return
	}
	getter := d.reactionObjectGetter()
	if getter == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "media proxy not configured")
		return
	}
	obj, err := getter.GetObject(ctx, key)
	if err != nil {
		d.Logger.Error("card audio telegram fetch", "err", err)
		apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
		return
	}
	tg, okTG, err := telegram.TelegramChatID(ctx, d.DB.Pool, profile.ID)
	if err != nil || !okTG || tg == 0 {
		apijson.DetailObject(w, http.StatusUnprocessableEntity, map[string]any{
			"code":         "telegram_chat_unavailable",
			"message":      "Чтобы получать уведомления, откройте бота в Telegram и нажмите «Start» / «Запустить», затем попробуйте снова.",
			"bot_username": strings.TrimPrefix(strings.TrimSpace(d.TelegramBotUsername), "@"),
		})
		return
	}
	filename := "filmony-card-audio"
	if strings.Contains(obj.ContentType, "mpeg") {
		filename += ".mp3"
	} else if i := strings.LastIndex(key, "."); i >= 0 {
		filename += key[i:]
	}
	if err := telegram.SendDocument(ctx, d.TelegramBotToken, tg, filename, obj.ContentType, obj.Body, "Аудио к карточке Filmony"); err != nil {
		if errors.Is(err, telegram.ErrChatUnavailable) {
			apijson.DetailObject(w, http.StatusUnprocessableEntity, map[string]any{
				"code":         "telegram_chat_unavailable",
				"message":      "Чтобы получать уведомления, откройте бота в Telegram и нажмите «Start» / «Запустить», затем попробуйте снова.",
				"bot_username": strings.TrimPrefix(strings.TrimSpace(d.TelegramBotUsername), "@"),
			})
			return
		}
		d.Logger.Error("card audio telegram send", "err", err)
		apijson.DetailError(w, http.StatusBadGateway, "telegram delivery failed")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]string{"status": "sent"})
}

func (d *Deps) resolveKinopoisk(w http.ResponseWriter, r *http.Request, rawURL string) (catalogID, filmID int, title string, poster *string, ok bool) {
	kp, err := catalog.ParseKinopoiskFilmID(rawURL)
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "url must be from kinopoisk.ru")
		return 0, 0, "", nil, false
	}
	ctx := r.Context()
	if kp32, convErr := safeint.Int32FromInt(kp); convErr == nil {
		row, dbErr := d.DB.Queries.GetFilmLookupByKinopoiskID(ctx, kp32)
		if dbErr == nil {
			filmID = int(row.ID)
			title = row.Title
			poster = pgconv.TextPtr(row.PosterUrl)
			ext := strconv.Itoa(kp)
			dbErr = d.DB.QueryRow(ctx, `
INSERT INTO catalog_item (provider, external_id, film_id)
VALUES ('kinopoisk', $1, $2)
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id
RETURNING id`, ext, filmID).Scan(&catalogID)
			if dbErr != nil {
				apijson.DetailError(w, http.StatusInternalServerError, "internal error")
				return 0, 0, "", nil, false
			}
			return catalogID, filmID, title, poster, true
		}
		if !errors.Is(dbErr, pgx.ErrNoRows) {
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return 0, 0, "", nil, false
		}
	}
	if d.Kinopoisk == nil {
		apijson.DetailError(w, http.StatusBadGateway, "kinopoisk is not configured")
		return 0, 0, "", nil, false
	}
	film, err := d.Kinopoisk.GetFilm(kp)
	if err != nil {
		apijson.DetailError(w, http.StatusBadGateway, err.Error())
		return 0, 0, "", nil, false
	}
	err = d.DB.QueryRow(ctx, `
INSERT INTO film (kinopoisk_id, title, year, poster_url, genres, short_description, description, imdb_id)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  title = EXCLUDED.title,
  year = EXCLUDED.year,
  poster_url = EXCLUDED.poster_url,
  genres = EXCLUDED.genres,
  short_description = EXCLUDED.short_description,
  description = EXCLUDED.description,
  imdb_id = EXCLUDED.imdb_id
RETURNING id`, film.KinopoiskID, film.Title, film.Year, film.PosterURL, film.Genres, film.ShortDescription, film.Description, film.ImdbID).Scan(&filmID)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return 0, 0, "", nil, false
	}
	ext := strconv.Itoa(film.KinopoiskID)
	err = d.DB.QueryRow(ctx, `
INSERT INTO catalog_item (provider, external_id, film_id)
VALUES ('kinopoisk', $1, $2)
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id
RETURNING id`, ext, filmID).Scan(&catalogID)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return 0, 0, "", nil, false
	}
	return catalogID, filmID, film.Title, film.PosterURL, true
}

func (d *Deps) handleCatalogResolve(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	var body struct {
		Provider string `json:"provider"`
		URL      string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if body.Provider != "" && body.Provider != "kinopoisk" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "unsupported catalog provider")
		return
	}
	cid, fid, title, poster, ok := d.resolveKinopoisk(w, r, body.URL)
	if !ok {
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{
		"catalog_item_id": cid,
		"provider":        "kinopoisk",
		"external_id":     strconv.Itoa(fid),
		"title":           title,
		"cover_url":       poster,
		"film":            map[string]any{"id": fid, "title": title, "poster_url": poster},
	})
}

func (d *Deps) handleCatalogResolveByURL(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if strings.Contains(body.URL, "youtube.com") || strings.Contains(body.URL, "youtu.be") {
		apijson.Write(w, http.StatusOK, map[string]any{
			"provider": "youtube", "kind": "video", "source_url": body.URL, "title": "YouTube",
		})
		return
	}
	cid, fid, title, poster, ok := d.resolveKinopoisk(w, r, body.URL)
	if !ok {
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{
		"catalog_item_id": cid,
		"provider":        "kinopoisk",
		"kind":            "film",
		"title":           title,
		"cover_url":       poster,
		"film":            map[string]any{"id": fid, "title": title, "poster_url": poster},
	})
}

func (d *Deps) handleFilmResolve(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	_, fid, title, poster, ok := d.resolveKinopoisk(w, r, body.URL)
	if !ok {
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{"id": fid, "title": title, "poster_url": poster})
}

func (d *Deps) handleCreateWatchlist(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	var body struct {
		FilmID           *int            `json:"film_id"`
		CatalogItemID    *int            `json:"catalog_item_id"`
		CardID           string          `json:"card_id"`
		ProviderMeta     json.RawMessage `json:"provider_meta"`
		WatchTag         string          `json:"watch_tag"`
		Company          string          `json:"company"`
		CategoryID       *int            `json:"category_id"`
		WatchNote        string          `json:"watch_note"`
		WatchWithUserIDs []uuid.UUID     `json:"watch_with_user_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if body.FilmID == nil && body.CatalogItemID == nil && strings.TrimSpace(body.CardID) == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "card reference required")
		return
	}
	result, err := watchlist.CreateEntry(r.Context(), d.DB.Pool, watchlist.CreateEntryInput{
		UserID:           profile.ID,
		FilmID:           body.FilmID,
		CatalogItemID:    body.CatalogItemID,
		CardID:           body.CardID,
		ProviderMeta:     body.ProviderMeta,
		WatchTag:         body.WatchTag,
		Company:          body.Company,
		CategoryID:       body.CategoryID,
		WatchNote:        body.WatchNote,
		WatchWithUserIDs: body.WatchWithUserIDs,
	})
	if err != nil {
		switch {
		case errors.Is(err, watchlist.ErrCardReferenceRequired):
			apijson.DetailError(w, http.StatusUnprocessableEntity, "card reference required")
		case errors.Is(err, watchlist.ErrFilmNotFound):
			apijson.DetailError(w, http.StatusNotFound, "film not found")
		case errors.Is(err, watchlist.ErrCatalogItemNotFound):
			apijson.DetailError(w, http.StatusNotFound, "catalog item not found")
		case errors.Is(err, watchlist.ErrDuplicateEntry):
			apijson.DetailError(w, http.StatusConflict, "watchlist entry already exists")
		case errors.Is(err, watchlist.ErrMovieCardExists):
			apijson.DetailError(w, http.StatusConflict, "movie card already exists")
		default:
			d.Logger.Error("create watchlist", "err", err)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	item, err := profiledomain.HydrateWatchlistEntryForUser(r.Context(), d.DB.Pool, profile.ID, result.EntryID)
	if err != nil {
		d.Logger.Error("hydrate watchlist entry", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusCreated, item)
}

func (d *Deps) handlePatchWatchlist(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "entry_id"))
	var body struct {
		WatchTag         *string     `json:"watch_tag"`
		Company          *string     `json:"company"`
		CategoryID       *int        `json:"category_id"`
		WatchNote        *string     `json:"watch_note"`
		WatchWithUserIDs []uuid.UUID `json:"watch_with_user_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	company := ""
	if body.Company != nil {
		company = *body.Company
	}
	note := ""
	if body.WatchNote != nil {
		note = *body.WatchNote
	}
	tag := ""
	if body.WatchTag != nil {
		tag = *body.WatchTag
	}
	err := watchlist.PatchEntry(r.Context(), d.DB.Pool, watchlist.PatchEntryInput{
		UserID:           profile.ID,
		EntryID:          id,
		Company:          company,
		WatchNote:        note,
		CategoryID:       body.CategoryID,
		WatchWithUserIDs: body.WatchWithUserIDs,
		WatchTag:         tag,
	})
	if err != nil {
		switch {
		case errors.Is(err, watchlist.ErrWatchlistEntryNotFound):
			apijson.DetailError(w, http.StatusNotFound, "not found")
		case errors.Is(err, watchlist.ErrCategoryNotOwned):
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid category_id")
		default:
			d.Logger.Error("patch watchlist", "err", err)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	item, err := profiledomain.HydrateWatchlistEntryForUser(r.Context(), d.DB.Pool, profile.ID, id)
	if err != nil {
		d.Logger.Error("hydrate watchlist entry", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handleCreateTasteQuizSession(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		OwnerUserID uuid.UUID `json:"owner_user_id"`
		InviteToken *string   `json:"invite_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.OwnerUserID == uuid.Nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	can, err := tastequiz.CheckCanPlay(r.Context(), d.DB.Queries, profile.ID, body.OwnerUserID, body.InviteToken)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "owner not found")
		return
	}
	if !can.CanPlay {
		code := http.StatusConflict
		detail := "cannot play"
		if can.Reason != nil {
			detail = *can.Reason
			if *can.Reason == "not_following" || *can.Reason == "owner_insufficient_cards" {
				code = http.StatusForbidden
			}
		}
		apijson.DetailError(w, code, detail)
		return
	}
	sid := uuid.New()
	if _, err := d.DB.Exec(r.Context(), `
INSERT INTO taste_quiz_session (id, guesser_user_id, owner_user_id, status, round_points)
VALUES ($1,$2,$3,'active',0)`, sid, profile.ID, body.OwnerUserID); err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	rows, err := d.DB.Query(r.Context(), `
SELECT uc.id, COALESCE(f.title, uc.display_title, ''), uc.rating, uc.company, uc.mood_before, uc.mood_after, uc.watch_note
FROM user_card uc
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE AND uc.rating >= 1
ORDER BY random() LIMIT 10`, body.OwnerUserID)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()
	order := 0
	for rows.Next() {
		var cardID int
		var title, company, before, after, note string
		var rating float64
		if err := rows.Scan(&cardID, &title, &rating, &company, &before, &after, &note); err != nil {
			continue
		}
		_, _ = d.DB.Exec(r.Context(), `
INSERT INTO taste_quiz_session_card (
  id, session_id, card_id, order_index, snapshot_title, snapshot_company, snapshot_mood_before,
  snapshot_owner_rating, snapshot_mood_after, snapshot_watch_note
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			uuid.New(), sid, cardID, order, title, company, before, rating, after, note)
		order++
	}
	apijson.Write(w, http.StatusOK, map[string]any{"id": sid, "status": "active", "owner_user_id": body.OwnerUserID})
}

func (d *Deps) handleSubmitTasteQuizAnswer(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	sid, err := uuid.Parse(chi.URLParam(r, "session_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid session")
		return
	}
	var body struct {
		SessionCardID uuid.UUID `json:"session_card_id"`
		GuessRating   float64   `json:"guess_rating"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	guess := math.Round(body.GuessRating*2) / 2
	if guess < 1 || guess > 10 || math.Abs(guess-body.GuessRating) > 1e-6 {
		apijson.DetailError(w, http.StatusBadRequest, "invalid rating")
		return
	}
	var ownerRating float64
	var answered *float64
	err = d.DB.QueryRow(r.Context(), `
SELECT c.snapshot_owner_rating, c.guess_rating
FROM taste_quiz_session_card c
JOIN taste_quiz_session s ON s.id = c.session_id
WHERE c.id = $1 AND s.id = $2 AND s.guesser_user_id = $3`, body.SessionCardID, sid, profile.ID).Scan(&ownerRating, &answered)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "session card not found")
		return
	}
	if answered != nil {
		apijson.DetailError(w, http.StatusConflict, "already answered")
		return
	}
	delta := math.Abs(guess - ownerRating)
	points := 0.0
	verdict := "miss"
	switch delta {
	case 0:
		points, verdict = 1, "exact"
	case 0.5:
		points, verdict = 0.5, "close"
	}
	_, err = d.DB.Exec(r.Context(), `
UPDATE taste_quiz_session_card SET guess_rating = $2, points = $3, verdict_key = $4, answered_at = now()
WHERE id = $1`, body.SessionCardID, guess, points, verdict)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	_, _ = d.DB.Exec(r.Context(), `UPDATE taste_quiz_session SET round_points = round_points + $2 WHERE id = $1`, sid, points)
	var left int
	_ = d.DB.QueryRow(r.Context(), `SELECT count(*) FROM taste_quiz_session_card WHERE session_id = $1 AND guess_rating IS NULL`, sid).Scan(&left)
	completed := left == 0
	if completed {
		_, _ = d.DB.Exec(r.Context(), `UPDATE taste_quiz_session SET status = 'completed' WHERE id = $1`, sid)
		var owner uuid.UUID
		var roundPoints float64
		if err := d.DB.QueryRow(r.Context(), `
SELECT owner_user_id, round_points FROM taste_quiz_session WHERE id = $1`, sid).Scan(&owner, &roundPoints); err == nil {
			d.enqueue(r.Context(), jobs.TypeTelegramDeliverTasteQuizComplete, map[string]any{
				"session_id":      sid.String(),
				"owner_user_id":   owner.String(),
				"guesser_user_id": profile.ID.String(),
				"round_points":    fmt.Sprintf("%g", roundPoints),
			})
		}
	}
	apijson.Write(w, http.StatusOK, map[string]any{
		"session_completed": completed,
		"points":            points,
		"verdict_key":       verdict,
	})
}

func (d *Deps) handleAbandonTasteQuiz(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	sid, err := uuid.Parse(chi.URLParam(r, "session_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid session")
		return
	}
	tag, err := d.DB.Exec(r.Context(), `
UPDATE taste_quiz_session SET status = 'abandoned' WHERE id = $1 AND guesser_user_id = $2 AND status = 'active'`, sid, profile.ID)
	if err != nil || tag.RowsAffected() == 0 {
		apijson.DetailError(w, http.StatusConflict, "session not active")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{"id": sid, "status": "abandoned"})
}

func (d *Deps) handleTasteQuizKnowledgeBatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	var body struct {
		OwnerID        uuid.UUID   `json:"owner_id"`
		GuesserUserIDs []uuid.UUID `json:"guesser_user_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	items, err := tastequiz.BatchKnowledge(r.Context(), d.DB.Queries, body.OwnerID, body.GuesserUserIDs)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{"items": items})
}

func (d *Deps) handleTasteQuizKnowledgeBatchGuesser(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		OwnerUserIDs []uuid.UUID `json:"owner_user_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	items, err := tastequiz.BatchKnowledgeAsGuesser(r.Context(), d.DB.Queries, profile.ID, body.OwnerUserIDs)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{"items": items})
}

func (d *Deps) handleCreateTasteQuizInvite(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	token := hex.EncodeToString(mustRand(16))
	_, err := d.DB.Exec(r.Context(), `
INSERT INTO taste_quiz_invite (id, owner_user_id, token, expires_at)
VALUES ($1,$2,$3, now() + interval '14 days')`, uuid.New(), profile.ID, token)
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusCreated, map[string]any{
		"invite_token":        token,
		"share_url":           nil,
		"telegram_share_text": "Пройди квиз вкуса",
	})
}

func mustRand(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}
