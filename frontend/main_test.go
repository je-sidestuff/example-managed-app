package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestServesPageAndProxies(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("from backend " + r.URL.Path))
	}))
	defer backend.Close()
	u, _ := url.Parse(backend.URL)
	front := httptest.NewServer(newHandler(u))
	defer front.Close()

	resp, err := http.Get(front.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := new(strings.Builder)
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(buf.String(), "Example Managed App") {
		t.Fatalf("page: %d %q", resp.StatusCode, buf.String())
	}

	resp2, err := http.Get(front.URL + "/api/hello")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	buf2 := new(strings.Builder)
	_, _ = buf2.ReadFrom(resp2.Body)
	if buf2.String() != "from backend /api/hello" {
		t.Fatalf("proxy: %q", buf2.String())
	}
}
