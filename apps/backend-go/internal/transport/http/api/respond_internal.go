package api

import (
	"net/http"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/platform/sentryx"
)

func (d *Deps) respondInternalError(w http.ResponseWriter, r *http.Request, logMsg string, err error, op string) {
	d.Logger.Error(logMsg, "err", err, "op", op, "path", r.URL.Path)
	sentryx.CaptureError(err, map[string]string{
		"filmony.op":      op,
		"http.route":      r.URL.Path,
		"http.method":     r.Method,
	})
	apijson.DetailError(w, http.StatusInternalServerError, "internal error")
}