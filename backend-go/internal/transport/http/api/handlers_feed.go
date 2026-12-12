package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/feed"
)

func (d *Deps) handleGlobalFeed(w http.ResponseWriter, r *http.Request) {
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
	kind := feed.GlobalKind(r.URL.Query().Get("kind"))
	excludeOwn := strings.EqualFold(r.URL.Query().Get("exclude_own"), "true")
	page, err := feed.ListGlobal(r.Context(), d.DB.Pool, id, kind, cur, limit, excludeOwn)
	if err != nil {
		d.Logger.Error("global feed", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}