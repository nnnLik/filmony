package mediaproxy_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/mediaproxy"
)

func TestAllowedPosterHost(t *testing.T) {
	allowed := []string{
		"kinopoiskapiunofficial.tech",
		"www.kinopoiskapiunofficial.tech",
		"st.kp.yandex.net",
		"avatars.mds.yandex.net",
	}
	for _, h := range allowed {
		if !mediaproxy.AllowedPosterHost(h) {
			t.Fatalf("expected allowed: %q", h)
		}
	}
	for _, h := range []string{"evil.example", "localhost", "127.0.0.1"} {
		if mediaproxy.AllowedPosterHost(h) {
			t.Fatalf("expected disallowed: %q", h)
		}
	}
}

func TestParsePosterSource(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		raw := "https://kinopoiskapiunofficial.tech/images/posters/kp/6034.jpg"
		u, err := mediaproxy.ParsePosterSource(raw)
		if err != nil {
			t.Fatal(err)
		}
		if u.Host != "kinopoiskapiunofficial.tech" {
			t.Fatalf("host %q", u.Host)
		}
	})

	t.Run("reject http", func(t *testing.T) {
		_, err := mediaproxy.ParsePosterSource("http://kinopoiskapiunofficial.tech/x.jpg")
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("reject host", func(t *testing.T) {
		_, err := mediaproxy.ParsePosterSource("https://evil.example/x.jpg")
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("reject userinfo", func(t *testing.T) {
		_, err := mediaproxy.ParsePosterSource("https://user:pass@kinopoiskapiunofficial.tech/x.jpg")
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("reject empty src", func(t *testing.T) {
		_, err := mediaproxy.ParsePosterSource("")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestFetchPoster(t *testing.T) {
	u := &url.URL{
		Scheme: "https",
		Host:   "kinopoiskapiunofficial.tech",
		Path:   "/images/posters/kp/1.jpg",
	}
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Scheme != u.Scheme || req.URL.Host != u.Host || req.URL.Path != u.Path {
				t.Fatalf("unexpected url %s", req.URL)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("jpeg-bytes")),
				Header:     http.Header{"Content-Type": []string{"image/jpeg"}},
			}, nil
		}),
	}
	body, ct, err := mediaproxy.FetchPoster(context.Background(), client, u)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "jpeg-bytes" || ct != "image/jpeg" {
		t.Fatalf("body %q ct %q", body, ct)
	}
}

func TestFetchPosterRejects(t *testing.T) {
	dummy := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			t.Fatalf("unexpected request %s", req.URL)
			return nil, nil
		}),
	}

	t.Run("nil url", func(t *testing.T) {
		_, _, err := mediaproxy.FetchPoster(context.Background(), dummy, nil)
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("disallowed host", func(t *testing.T) {
		u, err := url.Parse("https://evil.example/x.jpg")
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = mediaproxy.FetchPoster(context.Background(), dummy, u)
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
