package mood

// GenresByMood maps picker moods to catalog genre names present in film.genres.
var GenresByMood = map[string][]string{
	"laugh": {"комедия", "мультфильм", "семейный"},
	"think": {"драма", "биография", "документальный", "история"},
	"scare": {"ужасы", "триллер"},
}

// Genres returns the genre list for a mood, or nil if the mood is unknown.
func Genres(mood string) []string {
	return GenresByMood[mood]
}
