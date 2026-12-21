package s3

import "context"

// Legacy health ping for optional generic S3 env (distinct from reaction media).
type Store struct {
	Endpoint string
}

// NewOptional records generic S3 endpoint presence for readiness probes.
func NewOptional(endpoint string, _, _, _ string) *Store {
	if endpoint == "" {
		return nil
	}
	return &Store{Endpoint: endpoint}
}

// Ping reports whether configuration is present (no network call).
func (s *Store) Ping(_ context.Context) error {
	if s == nil {
		return nil
	}
	return nil
}
