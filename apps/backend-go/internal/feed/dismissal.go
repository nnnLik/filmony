package feed

// Feed dismissal target types.
const (
	DismissTargetMediaNews = "media_news"
)

// ValidDismissTarget reports whether target_type is allowed for feed dismissals.
func ValidDismissTarget(targetType string) bool {
	return targetType == DismissTargetMediaNews
}
