package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWithWeb(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"index.html": "app", "assets/main.js": "js"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "api "+r.URL.Path) })
	handler := withWeb(api, dir, []string{"https://portal.example.com"})

	for path, want := range map[string]string{
		"/":                  "app",
		"/packages/123":      "app",
		"/assets/main.js":    "js",
		"/assets/missing.js": "app",
		"/api/packages/123":  "api /packages/123",
		"/api/updates/a.b.c": "api /updates/a.b.c",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != want {
			t.Errorf("%s: %d %q, want %q", path, rec.Code, got, want)
		}
	}
}

func TestFraming(t *testing.T) {
	origins, err := embedOrigins("https://portal.example.com, http://localhost:3000")
	if err != nil || len(origins) != 2 {
		t.Fatalf("origins: %v %v", origins, err)
	}
	for _, bad := range []string{"portal.example.com", "https://a.com/path", "https://a.com;script-src", "*"} {
		if _, err := embedOrigins(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for path, want := range map[string]string{
		"/":                 "frame-ancestors 'self'",
		"/embedded":         "frame-ancestors 'self'",
		"/embed/../users":   "frame-ancestors 'self'",
		"/embed":            "frame-ancestors 'self' https://portal.example.com http://localhost:3000",
		"/embed/packages/1": "frame-ancestors 'self' https://portal.example.com http://localhost:3000",
	} {
		if got := frameAncestors(path, origins); got != want {
			t.Errorf("%s: %q", path, got)
		}
	}
}
