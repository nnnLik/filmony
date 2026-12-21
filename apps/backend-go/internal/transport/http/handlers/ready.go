package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/filmony/filmony/backend-go/internal/platform/postgres"
	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
)

type dependencyCheck struct {
	Status string  `json:"status"`
	Detail *string `json:"detail,omitempty"`
}

type readinessResponse struct {
	Status string                     `json:"status"`
	Checks map[string]dependencyCheck `json:"checks,omitempty"`
}

// ReadyHandler pings Postgres and Redis similar to Python CheckBackendReadinessService.
type ReadyHandler struct {
	DB     *postgres.Pool
	Redis  *platformredis.Client
	IsProd bool
}

func (h ReadyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	checks := map[string]dependencyCheck{}
	status := "ok"
	code := http.StatusOK

	pg := h.checkPostgres(r.Context())
	checks["postgres"] = pg
	redisCheck := h.checkRedis(r.Context())
	checks["redis"] = redisCheck

	if pg.Status != "ok" || redisCheck.Status != "ok" {
		status = "error"
		code = http.StatusServiceUnavailable
	}

	if h.IsProd {
		if code != http.StatusOK {
			writeJSON(w, code, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": status})
		return
	}

	if code != http.StatusOK {
		writeJSON(w, code, readinessResponse{Status: status, Checks: checks})
		return
	}
	writeJSON(w, http.StatusOK, readinessResponse{Status: status, Checks: checks})
}

func (h ReadyHandler) checkPostgres(ctx context.Context) dependencyCheck {
	if h.DB == nil {
		d := "database_url_not_configured"
		return dependencyCheck{Status: "error", Detail: &d}
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := h.DB.Ping(cctx); err != nil {
		d := err.Error()
		return dependencyCheck{Status: "error", Detail: &d}
	}
	return dependencyCheck{Status: "ok"}
}

func (h ReadyHandler) checkRedis(ctx context.Context) dependencyCheck {
	if h.Redis == nil {
		d := "redis_url_not_configured"
		return dependencyCheck{Status: "error", Detail: &d}
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := h.Redis.Ping(cctx).Err(); err != nil {
		d := err.Error()
		return dependencyCheck{Status: "error", Detail: &d}
	}
	return dependencyCheck{Status: "ok"}
}
