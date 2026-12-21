package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
)

// Pool wraps pgxpool.Pool and sqlc Queries for health and future use cases.
type Pool struct {
	*pgxpool.Pool
	Queries *db.Queries
}

// NewPool connects using databaseURL. Caller must Close the pool when done.
func NewPool(ctx context.Context, databaseURL string) (*Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &Pool{Pool: pool, Queries: db.New(pool)}, nil
}

// Ping runs the sqlc health query.
func (p *Pool) Ping(ctx context.Context) error {
	_, err := p.Queries.Ping(ctx)
	return err
}
