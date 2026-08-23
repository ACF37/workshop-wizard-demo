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

func TestStaticHandler(t *testing.T) {
	directory := t.TempDir()
	writeTestFile(t, filepath.Join(directory, "index.html"), "wizard-index")
	writeTestFile(t, filepath.Join(directory, "app.js"), "wizard-asset")
	handler := staticHandler(directory)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "index", method: http.MethodGet, path: "/", wantStatus: http.StatusOK, wantBody: "wizard-index"},
		{name: "asset", method: http.MethodGet, path: "/app.js", wantStatus: http.StatusOK, wantBody: "wizard-asset"},
		{name: "route fallback", method: http.MethodGet, path: "/wizard/step", wantStatus: http.StatusOK, wantBody: "wizard-index"},
		{name: "missing asset", method: http.MethodGet, path: "/missing.js", wantStatus: http.StatusNotFound, wantBody: "404 page not found"},
		{name: "method", method: http.MethodPost, path: "/", wantStatus: http.StatusMethodNotAllowed, wantBody: "method not allowed"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			body, err := io.ReadAll(response.Result().Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), test.wantBody) {
				t.Fatalf("body = %q, want it to contain %q", body, test.wantBody)
			}
		})
	}
}

func TestWithinDirectory(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "tmp", "web")
	if !withinDirectory(root, filepath.Join(root, "assets", "app.js")) {
		t.Fatal("a nested asset should be accepted")
	}
	if withinDirectory(root, filepath.Join(root, "..", "secret.txt")) {
		t.Fatal("a path outside the web directory should be rejected")
	}
}

func TestEnvOr(t *testing.T) {
	t.Setenv("WIZARD_TEST_VALUE", "configured")
	if got := envOr("WIZARD_TEST_VALUE", "fallback"); got != "configured" {
		t.Fatalf("envOr = %q, want configured", got)
	}
	if got := envOr("WIZARD_TEST_MISSING", "fallback"); got != "fallback" {
		t.Fatalf("envOr = %q, want fallback", got)
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
