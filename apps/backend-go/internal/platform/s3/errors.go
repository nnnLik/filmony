package s3

import "errors"

var (
	ErrNotFound      = errors.New("object not found")
	ErrUnreachable   = errors.New("storage unreachable")
	ErrNotConfigured = errors.New("storage not configured")
)
