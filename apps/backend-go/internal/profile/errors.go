package profile

import "errors"

var (
	ErrNotFound              = errors.New("user not found")
	ErrInvalidCursor         = errors.New("invalid cursor")
	ErrInvalidCategoryFilter = errors.New("invalid category for user")
	ErrInvalidGenreFilter    = errors.New("invalid genre")
	ErrAvatarNotFound        = errors.New("not found")
	ErrAvatarNotConfigured   = errors.New("media proxy not configured")
	ErrAvatarUnreachable     = errors.New("storage unreachable")
)
