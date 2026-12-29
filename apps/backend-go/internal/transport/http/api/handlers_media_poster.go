package api

import (
	"errors"
	"net/http"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/mediaproxy"
)

func (d *Deps) handleMediaPoster(w http.ResponseWriter, r *http.Request) {
	u, err := mediaproxy.ParsePosterSource(r.URL.Query().Get("src"))
	if err != nil {
		if errors.Is(err, mediaproxy.ErrDisallowedHost) {
			apijson.DetailError(w, http.StatusBadRequest, "invalid poster source")
			return
		}
		apijson.DetailError(w, http.StatusBadRequest, "invalid poster source")
		return
	}
	client := d.posterHTTPClient()
	body, contentType, err := mediaproxy.FetchPoster(r.Context(), client, u)
	if err != nil {
		d.Logger.Error("media poster", "err", err, "src", u.Redacted())
		apijson.DetailError(w, http.StatusBadGateway, "poster unavailable")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (d *Deps) posterHTTPClient() *http.Client {
	if d.PosterHTTPClient != nil {
		return d.PosterHTTPClient
	}
	return mediaproxy.DefaultPosterClient()
}
