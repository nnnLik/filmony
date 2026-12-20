package medianews

// SourceLabel returns a short display name for a media RSS source slug.
func SourceLabel(slug string) string {
	switch slug {
	case "kinopoisk":
		return "Kinopoisk"
	case "film_ru":
		return "Film.ru"
	case "kg_portal":
		return "KG-Portal"
	default:
		return slug
	}
}
