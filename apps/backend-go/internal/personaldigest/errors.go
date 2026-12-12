package personaldigest

import "errors"

var (
	ErrNotFound      = errors.New("digest not found")
	ErrInvalidPeriod = errors.New("invalid period key")
)
