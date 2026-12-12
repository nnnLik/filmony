package http

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/filmony/filmony/backend-go/internal/transport/http/api"
	"github.com/filmony/filmony/backend-go/internal/transport/http/handlers"
)

// Server wraps the HTTP listener and router.
type Server struct {
	addr   string
	logger *slog.Logger
	http   *http.Server
}

// NewServer builds the API router and http.Server. wrapHandler, when non-nil, wraps the root
// handler (e.g. Sentry HTTP middleware for tracing).
func NewServer(addr string, logger *slog.Logger, deps api.Deps, wrapHandler func(http.Handler) http.Handler) *Server {
	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(RequestID)
	r.Use(Recoverer(logger))
	r.Use(AccessLog(logger))

	r.Get("/", handlers.Root)
	r.Get("/health", handlers.Health)
	r.Get("/health/ready", handlers.ReadyHandler{
		DB:     deps.DB,
		Redis:  deps.Redis,
		IsProd: deps.IsProd,
	}.ServeHTTP)

	r.Route("/api", func(r chi.Router) {
		api.Mount(r, &deps)
	})

	if !deps.IsProd {
		r.Get("/debug/sentry", handlers.SentryVerify)
	}

	root := http.Handler(r)
	if wrapHandler != nil {
		root = wrapHandler(root)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           root,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return &Server{addr: addr, logger: logger, http: srv}
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	s.logger.Info("http listening", "addr", s.addr)
	if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen: %w", err)
	}
	return nil
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

// Handler exposes the root http.Handler (for httptest).
func (s *Server) Handler() http.Handler {
	return s.http.Handler
}