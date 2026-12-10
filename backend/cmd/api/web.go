package main

import (
	"net/http"
	"path"
	"path/filepath"
)

func withWeb(api http.Handler, dir string) http.Handler {
	root := http.Dir(dir)
	files := http.FileServer(root)
	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", api))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if isFile(root, path.Clean(r.URL.Path)) {
			files.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
	return mux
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
