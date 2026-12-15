package main

import (
	"embed"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

const startupErrorHeader = "X-WeSync-Startup-Error"

//go:embed pages
var pageFS embed.FS

var (
	loadingPage = template.Must(template.ParseFS(pageFS, "pages/loading.html"))
	errorPage   = template.Must(template.ParseFS(pageFS, "pages/error.html"))
)

func newProxy(app *App, targetURL string) http.Handler {
	target, _ := url.Parse(targetURL)
	backend := httputil.NewSingleHostReverseProxy(target)
	director := backend.Director
	backend.Director = func(r *http.Request) {
		director(r)
		r.Host = target.Host
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if msg, failed := app.startupError(); failed {
			w.Header().Set(startupErrorHeader, "1")
			servePage(w, http.StatusServiceUnavailable, errorPage, struct{ Message string }{msg})
			return
		}
		if !isBackendReady() {
			servePage(w, http.StatusOK, loadingPage, struct{ ErrorHeader string }{startupErrorHeader})
			return
		}
		if r.URL.Path == "/api/folder/pick" && r.Method == http.MethodGet {
			serveNativeFolderPick(w, app)
			return
		}
		backend.ServeHTTP(w, r)
	})
}

func servePage(w http.ResponseWriter, status int, page *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, must-revalidate")
	w.WriteHeader(status)
	if err := page.Execute(w, data); err != nil {
		log.Printf("app: render %s: %v", page.Name(), err)
	}
}

func serveNativeFolderPick(w http.ResponseWriter, app *App) {
	dir := app.PickFolder()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"path": dir}) //nolint:errcheck
}
