package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServer_EmbeddedUI_Index(t *testing.T) {
	server := NewServer(":0", NewStore())

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	server.httpServer.Handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", w.Code, http.StatusOK)
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("GET / Content-Type = %q, want text/html", ct)
	}
	body := w.Body.String()
	expected := []string{
		"InferCost",
		"styles.css",
		"app.js",
		"Infrastructure Economics",
		"Cloud Comparison",
		"Break-Even Analysis",
		"Token Budgets",
	}
	for _, want := range expected {
		if !strings.Contains(body, want) {
			t.Errorf("GET / response missing expected text %q", want)
		}
	}
}

func TestServer_EmbeddedUI_Assets(t *testing.T) {
	server := NewServer(":0", NewStore())

	assets := []struct {
		path        string
		wantCT      string
		wantContain string
	}{
		{path: "/styles.css", wantCT: "text/css", wantContain: "--accent"},
		{path: "/app.js", wantCT: "javascript", wantContain: "/api/v1/costs/current"},
		{path: "/logo.svg", wantCT: "image/svg+xml", wantContain: "<svg"},
	}

	for _, tc := range assets {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.path, nil)
			w := httptest.NewRecorder()
			server.httpServer.Handler.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d", tc.path, w.Code, http.StatusOK)
			}
			if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, tc.wantCT) {
				t.Errorf("GET %s Content-Type = %q, want substring %q", tc.path, ct, tc.wantCT)
			}
			if !strings.Contains(w.Body.String(), tc.wantContain) {
				t.Errorf("GET %s body missing %q", tc.path, tc.wantContain)
			}
		})
	}
}

func TestServer_UnknownAPIPathReturnsJSON404(t *testing.T) {
	server := NewServer(":0", NewStore())

	req := httptest.NewRequest("GET", "/api/v1/does-not-exist", nil)
	w := httptest.NewRecorder()
	server.httpServer.Handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("GET /api/v1/does-not-exist status = %d, want %d", w.Code, http.StatusNotFound)
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("unknown API route Content-Type = %q, want application/json", ct)
	}
}
