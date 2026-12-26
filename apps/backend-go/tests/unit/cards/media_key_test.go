package cards_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/cards"
)

func TestObjectKeyFromAudioURL(t *testing.T) {
	t.Run("new prefix", func(t *testing.T) {
		raw := "https://cdn.example/bucket/user_media/movie_card_audio/abc.mp3"
		key, ok := cards.ObjectKeyFromAudioURL(raw)
		if !ok || key != "user_media/movie_card_audio/abc.mp3" {
			t.Fatalf("key %q ok %v", key, ok)
		}
	})

	t.Run("legacy prefix", func(t *testing.T) {
		raw := "https://cdn.example/bucket/card-audio/user-uuid/file.mp3"
		key, ok := cards.ObjectKeyFromAudioURL(raw)
		if !ok || key != "card-audio/user-uuid/file.mp3" {
			t.Fatalf("key %q ok %v", key, ok)
		}
	})

	t.Run("legacy key direct", func(t *testing.T) {
		if !cards.IsSafeMediaKey("card-audio/uuid/recording.webm") {
			t.Fatal("expected legacy key to be safe")
		}
	})

	t.Run("unsafe", func(t *testing.T) {
		if _, ok := cards.ObjectKeyFromAudioURL("https://evil.example/foo"); ok {
			t.Fatal("expected unsafe url to fail")
		}
		if cards.IsSafeMediaKey("card-audio/../secret.mp3") {
			t.Fatal("expected path traversal to be unsafe")
		}
		if cards.IsSafeMediaKey("") {
			t.Fatal("expected empty key to be unsafe")
		}
		if cards.IsSafeMediaKey("other/prefix/file.mp3") {
			t.Fatal("expected unknown prefix to be unsafe")
		}
	})

	t.Run("cover unchanged", func(t *testing.T) {
		if !cards.IsSafeMediaKey("user_media/user_card_covers/user/file.jpg") {
			t.Fatal("expected cover key to remain safe")
		}
	})
}
