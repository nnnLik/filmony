package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/collections"
	"github.com/filmony/filmony/backend-go/internal/gate"
	"github.com/filmony/filmony/backend-go/internal/watchlist"
)

func (d *Deps) optionalViewerID(r *http.Request) *uuid.UUID {
	if id, ok := auth.UserID(r); ok {
		return &id
	}
	return nil
}

func (d *Deps) loadGateRequest(w http.ResponseWriter, r *http.Request) (gate.StatusResponse, bool) {
	token := d.Auth.TokenFromRequest(r)
	if token == "" {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return gate.StatusResponse{}, false
	}
	gateID, err := auth.DecodeGateSessionJWT(d.Auth.JWTSecret, token)
	if err != nil {
		apijson.DetailError(w, http.StatusUnauthorized, "invalid gate session")
		return gate.StatusResponse{}, false
	}
	if !d.requireDB(w) {
		return gate.StatusResponse{}, false
	}
	row, err := gate.GetStatusByID(r.Context(), d.DB.Queries, gateID)
	if err != nil {
		if errors.Is(err, gate.ErrNotFound) {
			apijson.DetailError(w, http.StatusUnauthorized, "gate request not found")
			return gate.StatusResponse{}, false
		}
		d.Logger.Error("gate status", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return gate.StatusResponse{}, false
	}
	return row, true
}

func (d *Deps) handleCollectionsList(w http.ResponseWriter, r *http.Request) {
	if !d.requireDB(w) {
		return
	}
	var kind *string
	if k := r.URL.Query().Get("kind"); k != "" {
		kind = &k
	}
	includePreviews := r.URL.Query().Get("include_previews") == "1"
	list, err := collections.ListActive(r.Context(), d.DB.Queries, kind, d.optionalViewerID(r), includePreviews)
	if err != nil {
		d.Logger.Error("list collections", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, list)
}

func (d *Deps) handleCollectionBySlug(w http.ResponseWriter, r *http.Request) {
	if !d.requireDB(w) {
		return
	}
	slug := chi.URLParam(r, "slug")
	summary, err := collections.GetBySlug(r.Context(), d.DB.Queries, slug, d.optionalViewerID(r))
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "collection not found")
			return
		}
		d.Logger.Error("get collection", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, summary)
}

func (d *Deps) handleCollectionFilms(w http.ResponseWriter, r *http.Request) {
	if !d.requireDB(w) {
		return
	}
	slug := chi.URLParam(r, "slug")
	cursor := r.URL.Query().Get("cursor")
	var cursorPtr *string
	if cursor != "" {
		cursorPtr = &cursor
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 25
	}
	page, err := collections.ListFilms(r.Context(), d.DB.Queries, d.DB.Pool, slug, cursorPtr, limit, d.optionalViewerID(r))
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "collection not found")
			return
		}
		if errors.Is(err, collections.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		d.Logger.Error("collection films", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleGateStatus(w http.ResponseWriter, r *http.Request) {
	row, ok := d.loadGateRequest(w, r)
	if !ok {
		return
	}
	apijson.Write(w, http.StatusOK, row)
}

func (d *Deps) handleMyWatchlistOverlaps(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 20
	}
	page, err := watchlist.ListOverlaps(r.Context(), d.DB.Pool, profile.ID, limit)
	if err != nil {
		d.Logger.Error("watchlist overlaps", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleMyWatchlistEveningForTwo(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	partnerRaw := r.URL.Query().Get("partner_user_id")
	if partnerRaw == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "field required")
		return
	}
	partnerID, err := uuid.Parse(partnerRaw)
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid partner_user_id")
		return
	}
	pick, err := watchlist.PickEveningForTwo(r.Context(), d.DB.Pool, profile.ID, partnerID)
	if err != nil {
		if errors.Is(err, watchlist.ErrPartnerNotMutual) {
			apijson.DetailError(w, http.StatusForbidden, "not_mutual")
			return
		}
		if errors.Is(err, watchlist.ErrNoEveningPick) {
			apijson.DetailError(w, http.StatusNotFound, "no_evening_pick")
			return
		}
		d.Logger.Error("evening for two", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, pick)
}

func (d *Deps) handleMyWatchlistPresence(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	cardID := r.URL.Query().Get("card_id")
	if cardID == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "field required")
		return
	}
	present, err := watchlist.HasEntry(r.Context(), d.DB.Queries, profile.ID, cardID)
	if err != nil {
		d.Logger.Error("watchlist presence", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, watchlist.MembershipResponse{InWatchlist: present})
}

func (d *Deps) handleMyWatchlistFilmPresence(w http.ResponseWriter, r *http.Request) {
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
	var kinopoiskID int
	err := d.DB.QueryRow(r.Context(), `SELECT kinopoisk_id FROM film WHERE id = $1`, filmID).Scan(&kinopoiskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			apijson.Write(w, http.StatusOK, watchlist.MembershipResponse{InWatchlist: false})
			return
		}
		d.Logger.Error("film kinopoisk", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	cardID := watchlist.CardIDForKinopoisk(kinopoiskID)
	present, err := watchlist.HasEntry(r.Context(), d.DB.Queries, profile.ID, cardID)
	if err != nil {
		d.Logger.Error("watchlist film presence", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, watchlist.MembershipResponse{InWatchlist: present})
}

func (d *Deps) handleMyPlannedCard(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	q := r.URL.Query()
	cardID := q.Get("card_id")
	filmRaw := q.Get("film_id")
	catalogRaw := q.Get("catalog_item_id")
	var filmPtr, catalogPtr *int
	var cardIDPtr *string
	if cardID != "" {
		cardIDPtr = &cardID
	}
	if filmRaw != "" {
		fid, err := strconv.Atoi(filmRaw)
		if err != nil || fid < 1 {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid film_id")
			return
		}
		filmPtr = &fid
	}
	if catalogRaw != "" {
		cid, err := strconv.Atoi(catalogRaw)
		if err != nil || cid < 1 {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid catalog_item_id")
			return
		}
		catalogPtr = &cid
	}
	if cardIDPtr == nil && filmPtr == nil && catalogPtr == nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "provide card_id, film_id, or catalog_item_id")
		return
	}
	planned, err := watchlist.GetPlannedCard(r.Context(), d.DB.Pool, profile.ID, cardIDPtr, filmPtr, catalogPtr)
	if err != nil {
		d.Logger.Error("planned card", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if planned == nil {
		apijson.DetailError(w, http.StatusNotFound, "planned card not found")
		return
	}
	apijson.Write(w, http.StatusOK, planned)
}
