package filmpalette_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/filmpalette"
)

func TestExtractFromBytes_solidPNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	fill := color.RGBA{R: 200, G: 40, B: 40, A: 255}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, fill)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}

	pal, err := filmpalette.ExtractFromBytes(buf.Bytes())
	if err != nil {
		t.Fatalf("ExtractFromBytes: %v", err)
	}

	var r, g, b int
	if _, err := fmt.Sscanf(pal.Dominant, "#%02x%02x%02x", &r, &g, &b); err != nil {
		t.Fatalf("parse dominant %q: %v", pal.Dominant, err)
	}
	if r <= g || r <= b {
		t.Fatalf("dominant not red-ish: %s (R=%d G=%d B=%d)", pal.Dominant, r, g, b)
	}
}

func TestAllowPosterURL(t *testing.T) {
	tests := []struct {
		raw  string
		want bool
	}{
		{"http://evil.example/x.jpg", false},
		{"https://evil.example/x.jpg", false},
		{"https://image.tmdb.org/t/p/w500/x.jpg", true},
		{"https://avatars.mds.yandex.net/get-kinopoisk-image/x", true},
	}
	for _, tt := range tests {
		if got := filmpalette.AllowPosterURL(tt.raw); got != tt.want {
			t.Errorf("AllowPosterURL(%q) = %v, want %v", tt.raw, got, tt.want)
		}
	}
}
