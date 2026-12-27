package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/filmony/filmony/backend-go/internal/feedprefs"
)

func (d *Deps) handleHideFeedSource(w http.ResponseWriter, r *http.Request) {
	user, ok := d.loadCurrentUser(w, r)
	if !ok || !d.requireDB(w) {
		return
	}
	slug := chi.URLParam(r, "source_slug")
	if err := feedprefs.HideFeedSource(r.Context(), d.DB.Queries, user.ID, slug); err != nil {
		if errors.Is(err, feedprefs.ErrUnknownSource) {
			apijson.DetailError(w, http.StatusNotFound, "source not found")
			return
		}
		d.Logger.Error("hide feed source", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleFeedDismissal(w http.ResponseWriter, r *http.Request) {
	user, ok := d.loadCurrentUser(w, r)
	if !ok || !d.requireDB(w) {
		return
	}
	var body struct {
		TargetType string `json:"target_type"`
		TargetID   int    `json:"target_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if err := feedprefs.DismissFeedItem(r.Context(), d.DB.Queries, user.ID, body.TargetType, body.TargetID); err != nil {
		switch {
		case errors.Is(err, feedprefs.ErrInvalidDismissType):
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid target_type")
		case errors.Is(err, feedprefs.ErrUnknownDismissTarget):
			apijson.DetailError(w, http.StatusNotFound, "target not found")
		default:
			d.Logger.Error("feed dismissal", "err", err)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleCollectionNextFilm(w http.ResponseWriter, r *http.Request) {
	if !d.requireDB(w) {
		return
	}
	slug := chi.URLParam(r, "slug")
	resp, err := collections.GetNextFilm(r.Context(), d.DB.Queries, slug, d.optionalViewerID(r))
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "collection not found")
			return
		}
		if errors.Is(err, collections.ErrNoNextFilm) {
			apijson.DetailError(w, http.StatusNotFound, "no next film")
			return
		}
		d.Logger.Error("collection next film", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleCollectionNextFilms(w http.ResponseWriter, r *http.Request) {
	if !d.requireDB(w) {
		return
	}
	slug := chi.URLParam(r, "slug")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 3
	}
	items, err := collections.ListNextUnratedFilms(r.Context(), d.DB.Queries, slug, d.optionalViewerID(r), limit)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "collection not found")
			return
		}
		if errors.Is(err, collections.ErrNoNextFilm) {
			apijson.DetailError(w, http.StatusNotFound, "no next film")
			return
		}
		d.Logger.Error("collection next films", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, collections.NextFilmsPage{Items: items})
}

func (d *Deps) handlePutTrailerReminder(w http.ResponseWriter, r *http.Request) {
	user, ok := d.loadCurrentUser(w, r)
	if !ok || !d.requireDB(w) {
		return
	}
	var body struct {
		FilmID int `json:"film_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.FilmID < 1 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	if err := feedprefs.PutTrailerReminder(r.Context(), d.DB.Pool, user.ID, body.FilmID); err != nil {
		if err.Error() == "film not found" {
			apijson.DetailError(w, http.StatusNotFound, "film not found")
			return
		}
		d.Logger.Error("trailer reminder", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseCatalogFilmsOptions(r *http.Request, viewerAuthenticated bool) catalog.FilmsListOptions {
	opts := catalog.FilmsListOptions{IncludeFollowingPreview: viewerAuthenticated}
	if v := r.URL.Query().Get("include_following_preview"); v == "0" || v == "false" {
		opts.IncludeFollowingPreview = false
	}
	if v := r.URL.Query().Get("min_following_rating"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			opts.MinFollowingRating = &n
		}
	}
	if r.URL.Query().Get("in_viewer_collections") == "1" {
		opts.InViewerCollections = true
	}
	return opts
}
