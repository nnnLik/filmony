package catalog

import "testing"

func TestParseKinopoiskFilmID(t *testing.T) {
	id, err := ParseKinopoiskFilmID("https://www.kinopoisk.ru/film/326/")
	if err != nil || id != 326 {
		t.Fatalf("got %d %v", id, err)
	}
	if _, err := ParseKinopoiskFilmID("https://example.com/film/1"); err == nil {
		t.Fatal("expected host error")
	}
}
