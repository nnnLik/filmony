package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/medianews"
)

func (d *Deps) handleMediaNewsByID(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	clusterID, err := strconv.Atoi(chi.URLParam(r, "cluster_id"))
	if err != nil || clusterID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "media news not found")
		return
	}
	item, err := medianews.GetByID(r.Context(), d.DB.Pool, clusterID, viewerID)
	if err != nil {
		if errors.Is(err, medianews.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "media news not found")
			return
		}
		d.Logger.Error("media news", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handleMediaNewsComments(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	clusterID, err := strconv.Atoi(chi.URLParam(r, "cluster_id"))
	if err != nil || clusterID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "media news not found")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var cursor *int
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		n, err := strconv.Atoi(c)
		if err == nil && n >= 1 {
			cursor = &n
		}
	}
	page, err := medianews.ListComments(r.Context(), d.DB.Pool, viewerID, clusterID, nil, cursor, limit, true)
	if err != nil {
		if errors.Is(err, medianews.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "media news not found")
			return
		}
		d.Logger.Error("media news comments", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleMediaNewsCommentReplies(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	clusterID, err := strconv.Atoi(chi.URLParam(r, "cluster_id"))
	if err != nil || clusterID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "media news not found")
		return
	}
	commentID, err := strconv.Atoi(chi.URLParam(r, "comment_id"))
	if err != nil || commentID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "comment not found")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var cursor *int
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		n, err := strconv.Atoi(c)
		if err == nil && n >= 1 {
			cursor = &n
		}
	}
	page, err := medianews.ListComments(r.Context(), d.DB.Pool, viewerID, clusterID, &commentID, cursor, limit, false)
	if err != nil {
		if errors.Is(err, medianews.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "media news not found")
			return
		}
		if errors.Is(err, medianews.ErrCommentNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "comment not found")
			return
		}
		d.Logger.Error("media news comment replies", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}
