package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

//go:embed static
var static embed.FS

// newHandler serves the page and proxies /api to the backend.
func newHandler(backend *url.URL) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", httputil.NewSingleHostReverseProxy(backend))
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	return mux
}

func main() {
	port := os.Getenv("FRONTEND_PORT")
	if port == "" {
		port = "3100"
	}
	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://localhost:5100"
	}
	u, err := url.Parse(backendURL)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("frontend listening on :%s, proxying /api to %s", port, backendURL)
	log.Fatal(http.ListenAndServe(":"+port, newHandler(u)))
}
