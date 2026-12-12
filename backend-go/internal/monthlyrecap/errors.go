package monthlyrecap

import "errors"

var (
	// ErrNotFound when there is no rated activity in the requested period.
	ErrNotFound = errors.New("recap not found")
	// ErrInvalidMonth when year/month are out of range.
	ErrInvalidMonth = errors.New("invalid month")
)
