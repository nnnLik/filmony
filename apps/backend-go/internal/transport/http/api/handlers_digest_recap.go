package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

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

func (d *Deps) handleUserMonthlyRecapLatest(w http.ResponseWriter, r *http.Request) {
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	d.servePublicMonthlyRecap(w, r, targetID, nil, nil)
}

func (d *Deps) handleUserMonthlyRecap(w http.ResponseWriter, r *http.Request) {
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	year, err := strconv.Atoi(chi.URLParam(r, "year"))
	if err != nil || year < 2000 || year > 2100 {
		apijson.DetailError(w, http.StatusNotFound, "recap not found")
		return
	}
	month, err := strconv.Atoi(chi.URLParam(r, "month"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "recap not found")
		return
	}
	d.servePublicMonthlyRecap(w, r, targetID, &year, &month)
}

func (d *Deps) servePublicMonthlyRecap(w http.ResponseWriter, r *http.Request, targetID uuid.UUID, year, month *int) {
	if !d.requireDB(w) {
		return
	}
	if !d.loadPublicUser(w, r, targetID) {
		return
	}
	var viewerID *uuid.UUID
	if id, ok := auth.UserID(r); ok {
		viewerID = &id
	}
	body, err := monthlyrecap.BuildPublicJSON(r.Context(), d.DB.Pool, targetID, year, month, viewerID)
	if err != nil {
		if errors.Is(err, monthlyrecap.ErrInvalidMonth) {
			apijson.DetailError(w, http.StatusNotFound, "recap not found")
			return
		}
		if errors.Is(err, monthlyrecap.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "recap not found")
			return
		}
		d.respondInternalError(w, r, "public monthly recap", err, "monthly_recap")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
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
		d.respondInternalError(w, r, "monthly recap", err, "monthly_recap")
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
		d.respondInternalError(w, r, "weekly digest", err, "weekly_digest")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
