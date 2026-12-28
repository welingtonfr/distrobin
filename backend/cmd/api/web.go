package main

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

func withWeb(api http.Handler, dir string, embedders []string) http.Handler {
	root := http.Dir(dir)
	files := http.FileServer(root)
	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", api))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if isFile(root, path.Clean(r.URL.Path)) {
			files.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", frameAncestors(r.URL.Path, embedders))
		w.Header().Set("Referrer-Policy", "no-referrer")
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
	return mux
}

func frameAncestors(requested string, embedders []string) string {
	sources := []string{"'self'"}
	if clean := path.Clean(requested); clean == "/embed" || strings.HasPrefix(clean, "/embed/") {
		sources = append(sources, embedders...)
	}
	return "frame-ancestors " + strings.Join(sources, " ")
}

func embedKey(secret, sessionSecret string) ([]byte, error) {
	if secret != "" && (len(secret) < 32 || secret == sessionSecret) {
		return nil, fmt.Errorf("EMBED_SECRET precisa ter ao menos 32 caracteres e ser diferente do JWT_SECRET")
	}
	return []byte(secret), nil
}

func embedOrigins(list string) ([]string, error) {
	origins := strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' })
	for _, origin := range origins {
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" ||
			origin != parsed.Scheme+"://"+parsed.Host || strings.ContainsAny(origin, ";'\"") {
			return nil, fmt.Errorf("origem inválida: %q", origin)
		}
	}
	return origins, nil
}

func isFile(root http.FileSystem, name string) bool {
	f, err := root.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	return err == nil && !info.IsDir()
}
