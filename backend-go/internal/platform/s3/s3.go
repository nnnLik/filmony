package s3

import "context"

// Store is a placeholder for object storage (RustFS / S3-compatible) integration.
type Store struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
}

// NewOptional returns a stub store when endpoint is set; methods are no-ops until implemented.
func NewOptional(endpoint, accessKey, secretKey, bucket string) *Store {
	if endpoint == "" {
		return nil
	}
	return &Store{
		Endpoint:  endpoint,
		AccessKey: accessKey,
		SecretKey: secretKey,
		Bucket:    bucket,
	}
}

// Ping reports whether configuration is present (no network call yet).
func (s *Store) Ping(_ context.Context) error {
	if s == nil {
		return nil
	}
	return nil
}