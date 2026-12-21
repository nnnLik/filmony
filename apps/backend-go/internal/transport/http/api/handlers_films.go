package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/films"
)

func (d *Deps) handleFilmCommunityCards(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	filmID, ok := parseFilmID(w, r)
	if !ok {
		return
	}
	if !d.ensureFilmExists(w, r, filmID) {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 20
	}
	page, err := films.ListCommunityCards(r.Context(), d.DB.Pool, filmID, cursor, limit)
	if err != nil {
		if errors.Is(err, catalog.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		d.Logger.Error("film community cards", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleFilmFollowingRatings(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	filmID, ok := parseFilmID(w, r)
	if !ok {
		return
	}
	if !d.ensureFilmExists(w, r, filmID) {
		return
	}
	fid := filmID
	result, err := cards.ListFollowingRatingsForTitle(r.Context(), d.DB.Queries, profile.ID, &fid, nil)
	if err != nil {
		if errors.Is(err, cards.ErrInvalidTitleRef) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid title ref")
			return
		}
		d.Logger.Error("film following ratings", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, result)
}

func (d *Deps) handleFilmCollections(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	filmID, ok := parseFilmID(w, r)
	if !ok {
		return
	}
	if !d.ensureFilmExists(w, r, filmID) {
		return
	}
	list, err := films.ListCollectionsForFilm(r.Context(), d.DB.Queries, filmID, profile.ID)
	if err != nil {
		d.Logger.Error("film collections", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, list)
}

func (d *Deps) handleFilmByID(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	filmID, ok := parseFilmID(w, r)
	if !ok {
		return
	}
	detail, err := films.GetDetail(r.Context(), d.DB.Pool, filmID, profile.ID)
	if err != nil {
		if errors.Is(err, films.ErrFilmNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "film not found")
			return
		}
		d.Logger.Error("film detail", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, detail)
}

func parseFilmID(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := chi.URLParam(r, "film_id")
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid film_id")
		return 0, false
	}
	return id, true
}

func (d *Deps) ensureFilmExists(w http.ResponseWriter, r *http.Request, filmID int) bool {
	var one int
	err := d.DB.QueryRow(r.Context(), `SELECT 1 FROM film WHERE id = $1`, filmID).Scan(&one)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "film not found")
		return false
	}
	return true
}
