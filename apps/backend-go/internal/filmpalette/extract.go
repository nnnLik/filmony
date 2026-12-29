package filmpalette

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

const (
	fetchTimeout     = 4 * time.Second
	maxPosterBytes   = 2 << 20 // 2 MiB
	colorBucketShift = 4       // 16 levels per channel → coarse buckets
)

// Palette holds dominant, accent, and muted colors as #rrggbb hex strings.
type Palette struct {
	Dominant string
	Accent   string
	Muted    string
}

// ExtractFromBytes decodes a poster image and derives a palette from sampled pixels.
func ExtractFromBytes(data []byte) (Palette, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Palette{}, fmt.Errorf("decode image: %w", err)
	}
	return extractFromImage(img)
}

// FetchAndExtract downloads a poster from an allowlisted HTTPS URL and extracts its palette.
// Relative paths (starting with /) are rejected; callers should use ExtractFromBytes for local files.
func FetchAndExtract(ctx context.Context, posterURL string) (Palette, error) {
	posterURL = strings.TrimSpace(posterURL)
	if strings.HasPrefix(posterURL, "/") {
		return Palette{}, fmt.Errorf("relative poster url not fetchable")
	}
	if !AllowPosterURL(posterURL) {
		return Palette{}, fmt.Errorf("poster url not allowed")
	}

	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, posterURL, nil)
	if err != nil {
		return Palette{}, fmt.Errorf("build request: %w", err)
	}

	client := &http.Client{Timeout: fetchTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return Palette{}, fmt.Errorf("fetch poster: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Palette{}, fmt.Errorf("fetch poster: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPosterBytes+1))
	if err != nil {
		return Palette{}, fmt.Errorf("read poster body: %w", err)
	}
	if len(body) > maxPosterBytes {
		return Palette{}, fmt.Errorf("poster exceeds size limit")
	}

	return ExtractFromBytes(body)
}

func extractFromImage(img image.Image) (Palette, error) {
	bounds := img.Bounds()
	if bounds.Empty() {
		return Palette{}, fmt.Errorf("empty image")
	}

	type bucket struct {
		key   uint32
		count int
		rSum  int64
		gSum  int64
		bSum  int64
	}

	buckets := make(map[uint32]*bucket)
	stepX := max(1, bounds.Dx()/32)
	stepY := max(1, bounds.Dy()/32)

	for y := bounds.Min.Y; y < bounds.Max.Y; y += stepY {
		for x := bounds.Min.X; x < bounds.Max.X; x += stepX {
			r8, g8, b8, _ := img.At(x, y).RGBA()
			r := uint8(r8 >> 8)
			g := uint8(g8 >> 8)
			b := uint8(b8 >> 8)
			if nearBlack(r, g, b) || nearWhite(r, g, b) {
				continue
			}
			key := bucketKey(r, g, b)
			bk := buckets[key]
			if bk == nil {
				bk = &bucket{key: key}
				buckets[key] = bk
			}
			bk.count++
			bk.rSum += int64(r)
			bk.gSum += int64(g)
			bk.bSum += int64(b)
		}
	}

	if len(buckets) == 0 {
		// Fallback: sample center pixel without skip.
		r8, g8, b8, _ := img.At(bounds.Min.X+bounds.Dx()/2, bounds.Min.Y+bounds.Dy()/2).RGBA()
		dom := rgbToHex(uint8(r8>>8), uint8(g8>>8), uint8(b8>>8))
		return Palette{
			Dominant: dom,
			Accent:   dom,
			Muted:    darkenHex(dom, 0.55),
		}, nil
	}

	var dominant *bucket
	for _, bk := range buckets {
		if dominant == nil || bk.count > dominant.count {
			dominant = bk
		}
	}

	dr := uint8(dominant.rSum / int64(dominant.count))
	dg := uint8(dominant.gSum / int64(dominant.count))
	db := uint8(dominant.bSum / int64(dominant.count))
	dominantHex := rgbToHex(dr, dg, db)

	var accentR, accentG, accentB uint8
	bestSat := -1.0
	for _, bk := range buckets {
		if bk.key == dominant.key {
			continue
		}
		r := uint8(bk.rSum / int64(bk.count))
		g := uint8(bk.gSum / int64(bk.count))
		b := uint8(bk.bSum / int64(bk.count))
		s := saturation(r, g, b)
		if s > bestSat {
			bestSat = s
			accentR, accentG, accentB = r, g, b
		}
	}
	if bestSat < 0 {
		accentR, accentG, accentB = dr, dg, db
	}

	return Palette{
		Dominant: dominantHex,
		Accent:   rgbToHex(accentR, accentG, accentB),
		Muted:    darkenHex(dominantHex, 0.55),
	}, nil
}

func bucketKey(r, g, b uint8) uint32 {
	return (uint32(r>>colorBucketShift) << 8) | (uint32(g>>colorBucketShift) << 4) | uint32(b>>colorBucketShift)
}

func nearBlack(r, g, b uint8) bool {
	return r < 24 && g < 24 && b < 24
}

func nearWhite(r, g, b uint8) bool {
	return r > 232 && g > 232 && b > 232
}

func saturation(r, g, b uint8) float64 {
	rf := float64(r) / 255
	gf := float64(g) / 255
	bf := float64(b) / 255
	maxC := math.Max(rf, math.Max(gf, bf))
	minC := math.Min(rf, math.Min(gf, bf))
	if maxC == 0 {
		return 0
	}
	return (maxC - minC) / maxC
}

func rgbToHex(r, g, b uint8) string {
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func darkenHex(hex string, factor float64) string {
	if len(hex) != 7 || hex[0] != '#' {
		return hex
	}
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return hex
	}
	return rgbToHex(uint8(float64(r)*factor), uint8(float64(g)*factor), uint8(float64(b)*factor))
}
