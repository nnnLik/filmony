package engagement

// CanonicalReactionTargetKind maps API/DB target_kind values to worker switch labels.
func CanonicalReactionTargetKind(kind string) string {
	switch kind {
	case "movie_card", "card":
		return "card"
	case "movie_card_comment", "card_comment":
		return "card_comment"
	default:
		return kind
	}
}
