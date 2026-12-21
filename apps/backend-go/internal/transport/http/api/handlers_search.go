package api

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/search"
)

const searchQMin = 2
const searchQMax = 64
const searchLimitDefault = 15
const searchLimitMax = 30

func (d *Deps) handleSearchCatalog(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) < searchQMin {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "query must be at least 2 characters after trimming")
		return
	}
	if utf8.RuneCountInString(q) > searchQMax {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "query must be at most 64 characters after trimming")
		return
	}
	limitCards := clampSearchLimit(queryInt(r, "limit_cards"))
	if limitCards == searchLimitDefault && r.URL.Query().Get("limit_films") != "" {
		limitCards = clampSearchLimit(queryInt(r, "limit_films"))
	}
	limitUsers := clampSearchLimit(queryInt(r, "limit_users"))

	cards, err := search.SearchCatalogCards(r.Context(), d.DB.Pool, q, limitCards)
	if err != nil {
		d.Logger.Error("search cards", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	users, err := search.SearchCatalogUsers(r.Context(), d.DB.Pool, q, limitUsers)
	if err != nil {
		d.Logger.Error("search users", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{
		"cards": cards,
		"films": cards,
		"users": users,
	})
}

func (d *Deps) handleSearchSuggestions(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	result, err := search.UserSuggestions(r.Context(), d.DB.Pool, profile.ID)
	if err != nil {
		d.Logger.Error("search suggestions", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, result)
}

func queryInt(r *http.Request, key string) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return 0
	}
	n, _ := strconv.Atoi(raw)
	return n
}

func (d *Deps) handleSearchMembers(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	limit := queryInt(r, "limit")
	page, err := search.ListCommunityMembers(r.Context(), d.DB.Pool, profile.ID, limit)
	if err != nil {
		d.Logger.Error("search members", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func clampSearchLimit(value int) int {
	if value == 0 {
		return searchLimitDefault
	}
	if value < 1 {
		return 1
	}
	if value > searchLimitMax {
		return searchLimitMax
	}
	return value
}
