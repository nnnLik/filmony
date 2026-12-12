package personaldigest

// friendsDigestSection is optional social lines (not ported yet).
type friendsDigestSection struct {
	TelegramLines []friendDigestLine `json:"telegram_lines"`
	InAppItems    []friendDigestLine `json:"in_app_items"`
}

type friendDigestLine struct {
	AuthorUserID  string  `json:"author_user_id"`
	AuthorDisplay string  `json:"author_display"`
	ProfileSlug   *string `json:"profile_slug"`
	LineText      string  `json:"line_text"`
}

// buildFriendsSection returns nil until friends digest is ported.
func buildFriendsSection() *friendsDigestSection {
	return nil
}
