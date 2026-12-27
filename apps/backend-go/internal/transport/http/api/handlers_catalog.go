package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/cards"
	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/platform/kinopoisk"
	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
)

type catalogItemDetailResponse struct {
	catalog.ItemDetail
	MyCardID *int `json:"my_card_id"`
}

func (d *Deps) handleCatalogSearch(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	provider := r.URL.Query().Get("provider")
	q, ok := parseCatalogSearchQuery(w, r)
	if !ok {
		return
	}
	page, limit, ok := parseCatalogPageLimit(w, r)
	if !ok {
		return
	}
	keyword := catalog.NormalizeSearchQuery(q)

	switch provider {
	case "kinopoisk":
		if utf8.RuneCountInString(keyword) < 3 {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "Query must contain at least 3 non-whitespace characters")
			return
		}
		if d.Kinopoisk == nil {
			apijson.DetailError(w, http.StatusBadGateway, "Kinopoisk client not configured")
			return
		}
		result, err := catalog.SearchKinopoiskLocalFirst(r.Context(), d.DB.Pool, d.Kinopoisk, keyword, page, limit)
		if err != nil {
			var te *kinopoisk.TransportError
			if errors.As(err, &te) {
				apijson.DetailError(w, http.StatusBadGateway, te.Msg)
				return
			}
			d.Logger.Error("catalog search kinopoisk", "err", err)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return
		}
		apijson.Write(w, http.StatusOK, result)
	case "rawg":
		if utf8.RuneCountInString(keyword) < 4 {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "Query must contain at least 4 non-whitespace characters for RAWG search")
			return
		}
		if d.RAWG == nil {
			apijson.DetailError(w, http.StatusBadGateway, "RAWG client not configured")
			return
		}
		result, err := catalog.SearchRAWGGames(r.Context(), d.DB.Pool, d.RAWG, keyword, limit, page)
		if err != nil {
			var te *rawg.TransportError
			if errors.As(err, &te) {
				d.Logger.Error("RAWG catalog search failed", "err", err)
				detail := strings.TrimSpace(te.Msg)
				if detail == "" {
					detail = "RAWG catalog search failed"
				}
				apijson.DetailError(w, http.StatusBadGateway, detail)
				return
			}
			d.Logger.Error("catalog search rawg", "err", err)
			apijson.DetailError(w, http.StatusInternalServerError, "internal error")
			return
		}
		apijson.Write(w, http.StatusOK, result)
	default:
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid provider")
	}
}

func (d *Deps) handleCatalogCandidates(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	q, ok := parseCatalogSearchQuery(w, r)
	if !ok {
		return
	}
	page, limit, ok := parseCatalogPageLimit(w, r)
	if !ok {
		return
	}
	if d.Kinopoisk == nil || d.RAWG == nil {
		apijson.DetailError(w, http.StatusBadGateway, "catalog providers not configured")
		return
	}
	result, err := catalog.SearchCandidates(r.Context(), d.DB.Pool, d.Kinopoisk, d.RAWG, q, page, limit)
	if err != nil {
		d.Logger.Error("catalog candidates", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, result)
}

func parseCatalogSearchQuery(w http.ResponseWriter, r *http.Request) (string, bool) {
	q := r.URL.Query().Get("q")
	if q == "" {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "q is required")
		return "", false
	}
	if utf8.RuneCountInString(q) > 128 {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "q too long")
		return "", false
	}
	return q, true
}

func parseCatalogPageLimit(w http.ResponseWriter, r *http.Request) (page, limit int, ok bool) {
	page = 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil || p < 1 {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid page")
			return 0, 0, false
		}
		page = p
	}
	limit = 15
	if raw := r.URL.Query().Get("limit"); raw != "" {
		l, err := strconv.Atoi(raw)
		if err != nil || l < 1 || l > 40 {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid limit")
			return 0, 0, false
		}
		limit = l
	}
	return page, limit, true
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
	opts := parseCatalogFilmsOptions(r, true)
	page, err := catalog.ListFilms(r.Context(), d.DB.Pool, cursor, limit, sort, period, titleQ, &vid, opts)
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
	if err := catalog.EnsureGameDescriptionForCatalogItem(r.Context(), d.DB.Pool, d.RAWG, catalogItemID); err != nil {
		d.Logger.Error("enrich game description", "catalog_item_id", catalogItemID, "err", err)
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
	myCardID, err := cards.MyCardIDForCatalogItem(r.Context(), d.DB.Queries, profile.ID, catalogItemID)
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
	result, err := cards.ListFollowingRatingsForTitle(r.Context(), d.DB.Queries, profile.ID, nil, &cid)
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
