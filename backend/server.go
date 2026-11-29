package main

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

// Server is the whole backend: it counts the greetings it has given.
type Server struct {
	greetings atomic.Int64
	farewells atomic.Int64
	// Temporary fruit counters (apple, pear, banana): they exist only to
	// exercise demo proposals and will be removed.
	apples, pears, bananas atomic.Int64
}

// Handler returns the backend's routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/hello", s.hello)
	mux.HandleFunc("/api/goodbye", s.goodbye)
	mux.HandleFunc("/api/apple", s.fruit("apple", &s.apples))
	mux.HandleFunc("/api/pear", s.fruit("pear", &s.pears))
	mux.HandleFunc("/api/banana", s.fruit("banana", &s.bananas))
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// hello: GET reports how many greetings have been given; POST gives one more.
func (s *Server) hello(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"count": s.greetings.Load()})
	case http.MethodPost:
		n := s.greetings.Add(1)
		writeJSON(w, http.StatusOK, map[string]any{
			"message": "Hello from the Go backend",
			"count":   n,
		})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

// fruit builds a temporary handler: GET reports the count, POST adds one.
func (s *Server) fruit(name string, c *atomic.Int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"count": c.Load()})
		case http.MethodPost:
			n := c.Add(1)
			writeJSON(w, http.StatusOK, map[string]any{"message": "A " + name + " from the Go backend", "count": n})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	}
}

// goodbye: GET reports how many farewells have been given; POST gives one more.
func (s *Server) goodbye(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"count": s.farewells.Load()})
	case http.MethodPost:
		n := s.farewells.Add(1)
		writeJSON(w, http.StatusOK, map[string]any{
			"message": "Goodbye from the Go backend",
			"count":   n,
		})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}
