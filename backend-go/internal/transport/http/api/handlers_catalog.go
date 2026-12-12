package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/catalog"
)

type catalogItemDetailResponse struct {
	catalog.ItemDetail
	MyCardID *int `json:"my_card_id"`
}

func (d *Deps) handleCatalogFilms(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	q := r.URL.Query()
	cursor := q.Get("cursor")
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit == 0 {
		limit = 20
	}
	sort := catalog.FilmsSort(q.Get("sort"))
	if sort == "" {
		sort = catalog.FilmsSortPopularity
	}
	period := catalog.FilmsPeriod(q.Get("period"))
	if period == "" {
		period = catalog.FilmsPeriodAllTime
	}
	titleQ := q.Get("q")
	vid := profile.ID
	page, err := catalog.ListFilms(r.Context(), d.DB.Pool, cursor, limit, sort, period, titleQ, &vid)
	if err != nil {
		if errors.Is(err, catalog.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		d.Logger.Error("catalog films", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleCatalogItemDetail(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	catalogItemID, ok := parsePositiveIntParam(w, r, "catalog_item_id")
	if !ok {
		return
	}
	detail, err := catalog.GetItemDetail(r.Context(), d.DB.Pool, catalogItemID)
	if err != nil {
		if errors.Is(err, catalog.ErrCatalogItemNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "catalog item not found")
			return
		}
		d.Logger.Error("catalog item detail", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	myCardID, err := cards.MyCardIDForCatalogItem(r.Context(), d.DB.Pool, profile.ID, catalogItemID)
	if err != nil {
		d.Logger.Error("catalog my card", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, catalogItemDetailResponse{ItemDetail: detail, MyCardID: myCardID})
}

func (d *Deps) handleCatalogCommunityCards(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	catalogItemID, ok := parsePositiveIntParam(w, r, "catalog_item_id")
	if !ok {
		return
	}
	detail, err := catalog.GetItemDetail(r.Context(), d.DB.Pool, catalogItemID)
	if err != nil {
		if errors.Is(err, catalog.ErrCatalogItemNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "catalog item not found")
			return
		}
		d.Logger.Error("catalog community cards detail", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	cid := catalogItemID
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 20
	}
	page, err := catalog.ListCommunityCards(r.Context(), d.DB.Pool, cursor, limit, &cid, detail.FilmID)
	if err != nil {
		if errors.Is(err, catalog.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		d.Logger.Error("catalog community cards", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleCatalogFollowingRatings(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	catalogItemID, ok := parsePositiveIntParam(w, r, "catalog_item_id")
	if !ok {
		return
	}
	if _, err := catalog.GetItemDetail(r.Context(), d.DB.Pool, catalogItemID); err != nil {
		if errors.Is(err, catalog.ErrCatalogItemNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "catalog item not found")
			return
		}
		d.Logger.Error("catalog following ratings detail", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	cid := catalogItemID
	result, err := cards.ListFollowingRatingsForTitle(r.Context(), d.DB.Pool, profile.ID, nil, &cid)
	if err != nil {
		if errors.Is(err, cards.ErrInvalidTitleRef) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid title ref")
			return
		}
		d.Logger.Error("catalog following ratings", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, result)
}

func parsePositiveIntParam(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	raw := chi.URLParam(r, name)
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid "+name)
		return 0, false
	}
	return id, true
}