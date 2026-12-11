package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/directors"
	"github.com/filmony/filmony/backend-go/internal/genres"
)

func (d *Deps) handleGenresList(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 50
	}
	page, err := genres.ListCatalog(r.Context(), d.DB.Pool, cursor, limit)
	if err != nil {
		if errors.Is(err, genres.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		d.Logger.Error("genres list", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleGenreSummary(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	slug := chi.URLParam(r, "slug")
	summary, err := genres.GetSummary(r.Context(), d.DB.Pool, slug)
	if err != nil {
		if errors.Is(err, genres.ErrGenreNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "genre not found")
			return
		}
		d.Logger.Error("genre summary", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, summary)
}

func (d *Deps) handleGenreFilms(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	slug := chi.URLParam(r, "slug")
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 20
	}
	vid := profile.ID
	page, err := genres.ListRatedFilms(r.Context(), d.DB.Pool, slug, cursor, limit, &vid)
	if err != nil {
		if errors.Is(err, genres.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		if errors.Is(err, genres.ErrGenreNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "genre not found")
			return
		}
		d.Logger.Error("genre films", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func parseKinopoiskID(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := chi.URLParam(r, "kinopoisk_id")
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid kinopoisk_id")
		return 0, false
	}
	return id, true
}

func (d *Deps) handleDirectorSummary(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	kp, ok := parseKinopoiskID(w, r)
	if !ok {
		return
	}
	summary, err := directors.GetSummary(r.Context(), d.DB.Pool, kp)
	if err != nil {
		if errors.Is(err, directors.ErrDirectorNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "director not found")
			return
		}
		d.Logger.Error("director summary", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, summary)
}

func (d *Deps) handleDirectorFilms(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	kp, ok := parseKinopoiskID(w, r)
	if !ok {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 20
	}
	vid := profile.ID
	page, err := directors.ListRatedFilms(r.Context(), d.DB.Pool, kp, cursor, limit, &vid)
	if err != nil {
		if errors.Is(err, directors.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		if errors.Is(err, directors.ErrDirectorNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "director not found")
			return
		}
		d.Logger.Error("director films", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleDirectorsList(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 50
	}
	page, err := directors.ListCatalog(r.Context(), d.DB.Pool, cursor, limit)
	if err != nil {
		if errors.Is(err, directors.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		d.Logger.Error("directors list", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}
