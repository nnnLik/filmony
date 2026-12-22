package cards_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/cards"
)

func TestObjectKeyFromAudioURL(t *testing.T) {
	raw := "https://cdn.example/bucket/user_media/movie_card_audio/abc.mp3"
	key, ok := cards.ObjectKeyFromAudioURL(raw)
	if !ok || key != "user_media/movie_card_audio/abc.mp3" {
		t.Fatalf("key %q ok %v", key, ok)
	}
	if _, ok := cards.ObjectKeyFromAudioURL("https://evil.example/foo"); ok {
		t.Fatal("expected unsafe url to fail")
	}
}
