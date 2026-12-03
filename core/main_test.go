package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		method, path, host string
		status             int
	}{
		{"GET", "/", address, 200},
		{"GET", "/api/v1/health", address, 200},
		{"HEAD", "/api/v1/health", address, 200},
		{"POST", "/api/v1/health", address, 405},
		{"GET", "/missing", address, 404},
		{"GET", "/", "evil.example", 403},
	} {
		t.Run(tc.method+tc.path+tc.host, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "http://"+tc.host+tc.path, nil)
			w := httptest.NewRecorder()
			handler().ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
			if w.Header().Get("Content-Security-Policy") == "" {
				t.Fatal("missing CSP")
			}
			if tc.method == "HEAD" && w.Body.Len() != 0 {
				t.Fatal("unexpected HEAD body")
			}
			if tc.status == 200 && tc.method == "GET" && tc.path == "/" && !strings.Contains(w.Body.String(), "UNBOUND") {
				t.Fatal("dashboard missing")
			}
			if tc.status == 200 && tc.method == "GET" && tc.path == "/api/v1/health" {
				var data map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil || data["status"] != "ok" || data["version"] != version || data["mode"] != "local" {
					t.Fatalf("invalid health response: %s", w.Body.String())
				}
			}
		})
	}
}
