package api

import (
	"net/http"
	"time"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/controversy"
)

func (d *Deps) handleWeeklyControversy(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	resp, err := controversy.GetCurrentWeek(r.Context(), d.DB.Pool, profile.ID, time.Now())
	if err != nil {
		d.Logger.Error("weekly controversy", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}
