package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
	"github.com/filmony/filmony/backend-go/internal/personaldigest"
)

func (d *Deps) handleMyLatestMonthlyRecap(w http.ResponseWriter, r *http.Request) {
	d.serveMonthlyRecap(w, r, nil, nil)
}

func (d *Deps) handleMyMonthlyRecap(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(chi.URLParam(r, "year"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid year")
		return
	}
	month, err := strconv.Atoi(chi.URLParam(r, "month"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid month")
		return
	}
	d.serveMonthlyRecap(w, r, &year, &month)
}

func (d *Deps) handleMyLatestWeeklyDigest(w http.ResponseWriter, r *http.Request) {
	d.serveWeeklyDigest(w, r, "")
}

func (d *Deps) handleMyWeeklyDigest(w http.ResponseWriter, r *http.Request) {
	d.serveWeeklyDigest(w, r, chi.URLParam(r, "period_key"))
}

func (d *Deps) handleMyLatestMonthlyDigest(w http.ResponseWriter, r *http.Request) {
	d.serveMonthlyRecap(w, r, nil, nil)
}

func (d *Deps) handleMyMonthlyDigest(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(chi.URLParam(r, "year"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid year")
		return
	}
	month, err := strconv.Atoi(chi.URLParam(r, "month"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid month")
		return
	}
	d.serveMonthlyRecap(w, r, &year, &month)
}

func (d *Deps) serveMonthlyRecap(w http.ResponseWriter, r *http.Request, year, month *int) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	var (
		body []byte
		err  error
	)
	if year != nil && month != nil {
		if *year < 2000 || *year > 2100 {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid year")
			return
		}
		body, err = monthlyrecap.BuildJSON(r.Context(), d.DB.Pool, id, *year, *month)
	} else {
		body, err = monthlyrecap.BuildLatestJSON(r.Context(), d.DB.Pool, id)
	}
	if err != nil {
		if errors.Is(err, monthlyrecap.ErrInvalidMonth) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid month")
			return
		}
		if errors.Is(err, monthlyrecap.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "recap not found")
			return
		}
		d.Logger.Error("monthly recap", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (d *Deps) serveWeeklyDigest(w http.ResponseWriter, r *http.Request, periodKey string) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	var (
		body []byte
		err  error
	)
	if periodKey == "" {
		body, err = personaldigest.BuildLatestWeeklyJSON(r.Context(), d.DB.Pool, id)
	} else {
		body, err = personaldigest.BuildWeeklyJSON(r.Context(), d.DB.Pool, id, periodKey)
	}
	if err != nil {
		if errors.Is(err, personaldigest.ErrInvalidPeriod) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid period key")
			return
		}
		if errors.Is(err, personaldigest.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "digest not found")
			return
		}
		d.Logger.Error("weekly digest", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
