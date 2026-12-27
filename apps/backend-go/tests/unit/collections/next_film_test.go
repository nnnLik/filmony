package collections_test

import (
	"errors"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/collections"
)

func TestErrNoNextFilmDistinct(t *testing.T) {
	if !errors.Is(collections.ErrNoNextFilm, collections.ErrNoNextFilm) {
		t.Fatal("sentinel mismatch")
	}
	if errors.Is(collections.ErrNotFound, collections.ErrNoNextFilm) {
		t.Fatal("should differ from not found")
	}
}
