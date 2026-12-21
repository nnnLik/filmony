package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/catalog"
	platforms3 "github.com/filmony/filmony/backend-go/internal/platform/s3"
)

func (d *Deps) handleCardsFeed(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var cur *string
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		cur = &c
	}
	mode := cards.FeedMode(r.URL.Query().Get("mode"))
	page, err := cards.ListPersonalFeed(r.Context(), d.DB.Pool, id, cur, limit, mode)
	if err != nil {
		d.Logger.Error("cards feed", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleWatchedInlinePicker(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := cards.ListWatchedInlinePicker(r.Context(), d.DB.Queries, id, r.URL.Query().Get("q"), limit)
	if err != nil {
		d.Logger.Error("watched inline picker", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleCardByID(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	cardID, err := strconv.Atoi(chi.URLParam(r, "card_id"))
	if err != nil || cardID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "movie card not found")
		return
	}
	if err := catalog.EnsureGameDescriptionForUserCard(r.Context(), d.DB.Pool, d.RAWG, cardID); err != nil {
		d.Logger.Error("enrich game description", "card_id", cardID, "err", err)
	}
	detail, err := cards.GetDetail(r.Context(), d.DB.Pool, d.DB.Queries, cardID, id)
	if err != nil {
		if errors.Is(err, cards.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "movie card not found")
			return
		}
		d.Logger.Error("card detail", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, detail)
}

func (d *Deps) handleCardFollowingRatings(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	cardID, err := strconv.Atoi(chi.URLParam(r, "card_id"))
	if err != nil || cardID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "movie card not found")
		return
	}
	list, err := cards.ListFollowingRatingsForCard(r.Context(), d.DB.Pool, d.DB.Queries, id, cardID)
	if err != nil {
		if errors.Is(err, cards.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "movie card not found")
			return
		}
		if errors.Is(err, cards.ErrInvalidTitleRef) {
			apijson.DetailError(w, http.StatusNotFound, "movie card not found")
			return
		}
		d.Logger.Error("following ratings", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, list)
}

func (d *Deps) handleCardComments(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	cardID, err := strconv.Atoi(chi.URLParam(r, "card_id"))
	if err != nil || cardID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "movie card not found")
		return
	}
	var cursor *int
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		v, err := strconv.Atoi(c)
		if err == nil {
			cursor = &v
		}
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := cards.ListComments(r.Context(), d.DB.Pool, d.DB.Queries, id, cardID, nil, cursor, limit, true)
	if err != nil {
		if errors.Is(err, cards.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "movie card not found")
			return
		}
		d.Logger.Error("card comments", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleCardCommentReplies(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	cardID, err := strconv.Atoi(chi.URLParam(r, "card_id"))
	if err != nil || cardID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "movie card not found")
		return
	}
	commentID, err := strconv.Atoi(chi.URLParam(r, "comment_id"))
	if err != nil || commentID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "comment not found")
		return
	}
	parent := commentID
	var cursor *int
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		v, err := strconv.Atoi(c)
		if err == nil {
			cursor = &v
		}
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := cards.ListComments(r.Context(), d.DB.Pool, d.DB.Queries, id, cardID, &parent, cursor, limit, false)
	if err != nil {
		if errors.Is(err, cards.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "movie card not found")
			return
		}
		if errors.Is(err, cards.ErrCommentNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "comment not found")
			return
		}
		d.Logger.Error("card comment replies", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleCardMedia(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimPrefix(chi.URLParam(r, "*"), "/")
	if !cards.IsSafeMediaKey(raw) {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	getter := d.reactionObjectGetter()
	if getter == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "media proxy not configured")
		return
	}
	result, err := getter.GetObject(r.Context(), strings.TrimLeft(raw, "/"))
	if err != nil {
		if errors.Is(err, platforms3.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		if errors.Is(err, platforms3.ErrUnreachable) {
			apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
			return
		}
		d.Logger.Error("card media", "err", err)
		apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Type", result.ContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result.Body)
}
