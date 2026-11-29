package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func do(t *testing.T, h http.Handler, method, path string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec.Code, body
}

func TestHealth(t *testing.T) {
	code, body := do(t, (&Server{}).Handler(), http.MethodGet, "/api/health")
	if code != 200 || body["status"] != "ok" {
		t.Fatalf("got %d %v", code, body)
	}
}

func TestHelloCounts(t *testing.T) {
	h := (&Server{}).Handler()
	_, body := do(t, h, http.MethodGet, "/api/hello")
	if body["count"] != float64(0) {
		t.Fatalf("expected 0 greetings, got %v", body)
	}
	code, body := do(t, h, http.MethodPost, "/api/hello")
	if code != 200 || body["message"] != "Hello from the Go backend" || body["count"] != float64(1) {
		t.Fatalf("got %d %v", code, body)
	}
	_, body = do(t, h, http.MethodGet, "/api/hello")
	if body["count"] != float64(1) {
		t.Fatalf("expected 1 greeting, got %v", body)
	}
}

func TestGoodbyeCounts(t *testing.T) {
	h := (&Server{}).Handler()
	code, body := do(t, h, http.MethodPost, "/api/goodbye")
	if code != 200 || body["message"] != "Goodbye from the Go backend" || body["count"] != float64(1) {
		t.Fatalf("goodbye: %d %v", code, body)
	}
	_, body = do(t, h, http.MethodGet, "/api/goodbye")
	if body["count"] != float64(1) {
		t.Fatalf("count: %v", body)
	}
}

func TestFruitCounts(t *testing.T) {
	h := (&Server{}).Handler()
	for _, f := range []string{"apple", "pear", "banana"} {
		code, body := do(t, h, http.MethodPost, "/api/"+f)
		if code != 200 || body["message"] != "A "+f+" from the Go backend" || body["count"] != float64(1) {
			t.Fatalf("%s: %d %v", f, code, body)
		}
	}
}

func TestHelloBadMethod(t *testing.T) {
	code, _ := do(t, (&Server{}).Handler(), http.MethodDelete, "/api/hello")
	if code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d", code)
	}
}
