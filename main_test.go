package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kevinburke/nacl"
)

func TestServer(t *testing.T) {
	mux := NewServeMux()
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("GET /: got code %d, want 200", w.Code)
	}
	if body := w.Body.String(); !strings.Contains(body, "Hello World") {
		t.Errorf("GET /: expected 'Hello World' in body, got %s", body)
	}
}

func TestSharedLayout(t *testing.T) {
	mux := NewServeMux()
	for _, tc := range []struct {
		path, title, heading string
	}{
		{"/", "Go HTML Template", "Hello World!"},
		{"/about", "About | Go HTML Template", "About"},
	} {
		t.Run(tc.heading, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != http.StatusOK {
				t.Fatalf("got status %d, want 200", w.Code)
			}
			body := w.Body.String()
			for _, part := range []string{
				"<header>", "</header>", "<footer>", "</footer>",
				"<title>" + tc.title + "</title>",
				"<h1>" + tc.heading + "</h1>",
				`href="/static/style.css?s=`,
			} {
				if n := strings.Count(body, part); n != 1 {
					t.Errorf("got %d occurrences of %q, want one", n, part)
				}
			}
		})
	}
}

func BenchmarkHomepage(b *testing.B) {
	mux := NewServeMux()
	s := httptest.NewServer(mux)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := http.Get(s.URL)
		if err != nil {
			b.Fatal(err)
		}
		if res.StatusCode != 200 {
			b.Fatalf("GET /: expected code 200, got %d", res.StatusCode)
		}
		n, err := io.ReadAll(res.Body)
		if err != nil {
			b.Fatal(err)
		}
		b.SetBytes(int64(len(n)))
		res.Body.Close()
	}
}

var sink string

// Just curious about how fast secretbox encryption is
func BenchmarkOpaque(b *testing.B) {
	key := nacl.NewKey()
	secret := "this is an average length message, about sixty characters long."
	b.SetBytes(int64(len(secret)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = opaque(secret, key)
	}
}
