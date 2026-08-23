package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workshop-wizard-demo/internal/runstate"
	"workshop-wizard-demo/internal/wizard"
)

const testFeedbackURL = "https://example.com/workshop-feedback"

func TestHealthAndWizardEndpoints(t *testing.T) {
	document, api := testAPI()

	health := performRequest(api, http.MethodGet, "/api/healthz", nil)
	assertJSONResponse(t, health, http.StatusOK)
	var healthBody struct {
		Status string `json:"status"`
	}
	decodeResponse(t, health, &healthBody)
	if healthBody.Status != "ok" {
		t.Fatalf("health status = %q, want ok", healthBody.Status)
	}

	wizardResponse := performRequest(api, http.MethodGet, "/api/wizard", nil)
	assertJSONResponse(t, wizardResponse, http.StatusOK)
	var body struct {
		Document    wizard.Document `json:"document"`
		FeedbackURL string          `json:"feedbackUrl"`
	}
	decodeResponse(t, wizardResponse, &body)
	if len(body.Document.Pages) != len(document.Pages) {
		t.Fatalf("wizard pages = %d, want %d", len(body.Document.Pages), len(document.Pages))
	}
	if body.FeedbackURL != testFeedbackURL {
		t.Fatalf("feedbackUrl = %q, want %q", body.FeedbackURL, testFeedbackURL)
	}
}

func TestCreateAndGetRun(t *testing.T) {
	_, api := testAPI()

	createdResponse := performRequest(api, http.MethodPost, "/api/runs", nil)
	assertJSONResponse(t, createdResponse, http.StatusCreated)
	var created runstate.Run
	decodeResponse(t, createdResponse, &created)
	if created.ID == "" {
		t.Fatal("created run has an empty ID")
	}
	if got, want := createdResponse.Header().Get("Location"), "/api/runs/"+created.ID; got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}
	if created.Tasks["prepare-room"] || !created.Tasks["confirm-copy"] {
		t.Fatalf("created task defaults = %#v", created.Tasks)
	}

	getResponse := performRequest(api, http.MethodGet, "/api/runs/"+created.ID, nil)
	assertJSONResponse(t, getResponse, http.StatusOK)
	var got runstate.Run
	decodeResponse(t, getResponse, &got)
	if got.ID != created.ID {
		t.Fatalf("GET run ID = %q, want %q", got.ID, created.ID)
	}
}

func TestPatchRun(t *testing.T) {
	_, api := testAPI()
	run := createRun(t, api)

	body := []byte(`{
		"course": {
			"name": "Go入門講習会",
			"description": "GoでHTTPサーバーを作ります",
			"target": "Go初心者",
			"goal": "自分でAPIを作れる",
			"datetime": "2026-09-01T18:00",
			"location": "第1講義室"
		},
		"tasks": {"prepare-room": true},
		"currentPage": 1,
		"completed": true
	}`)
	response := performRequest(api, http.MethodPatch, "/api/runs/"+run.ID, body)
	assertJSONResponse(t, response, http.StatusOK)
	var updated runstate.Run
	decodeResponse(t, response, &updated)

	if updated.Course.Name != "Go入門講習会" || updated.Course.Location != "第1講義室" {
		t.Fatalf("updated course = %#v", updated.Course)
	}
	if !updated.Tasks["prepare-room"] || updated.CurrentPage != 1 || !updated.Completed {
		t.Fatalf("updated run = %#v", updated)
	}

	getResponse := performRequest(api, http.MethodGet, "/api/runs/"+run.ID, nil)
	assertJSONResponse(t, getResponse, http.StatusOK)
	var persisted runstate.Run
	decodeResponse(t, getResponse, &persisted)
	if persisted.Course.Name != updated.Course.Name || !persisted.Tasks["prepare-room"] {
		t.Fatalf("persisted run = %#v, want update %#v", persisted, updated)
	}
}

func TestPatchRunRejectsBadRequests(t *testing.T) {
	_, api := testAPI()
	run := createRun(t, api)
	path := "/api/runs/" + run.ID

	tests := []struct {
		name string
		body []byte
	}{
		{name: "empty body", body: nil},
		{name: "null body", body: []byte(`null`)},
		{name: "unknown top-level field", body: []byte(`{"surprise": true}`)},
		{name: "unknown course field", body: []byte(`{"course":{"surprise":"x"}}`)},
		{name: "multiple JSON values", body: []byte(`{} {}`)},
		{name: "invalid page", body: []byte(`{"currentPage":2}`)},
		{name: "unknown task", body: []byte(`{"tasks":{"missing-task":true}}`)},
		{
			name: "body over 64 KiB",
			body: []byte(`{"course":{"name":"` + strings.Repeat("a", int(maxPatchBodyBytes)) + `"}}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := performRequest(api, http.MethodPatch, path, tt.body)
			assertJSONResponse(t, response, http.StatusBadRequest)
			var body struct {
				Error string `json:"error"`
			}
			decodeResponse(t, response, &body)
			if body.Error == "" {
				t.Fatal("error response has an empty message")
			}
		})
	}
}

func TestNotFoundAndMethodNotAllowed(t *testing.T) {
	_, api := testAPI()
	run := createRun(t, api)

	notFoundPaths := []string{
		"/api/unknown",
		"/api/runs/",
		"/api/runs/missing",
		"/api/runs/" + run.ID + "/extra",
	}
	for _, path := range notFoundPaths {
		t.Run("not found "+path, func(t *testing.T) {
			response := performRequest(api, http.MethodGet, path, nil)
			assertJSONResponse(t, response, http.StatusNotFound)
		})
	}

	methodTests := []struct {
		method string
		path   string
		allow  string
	}{
		{method: http.MethodPost, path: "/api/healthz", allow: http.MethodGet},
		{method: http.MethodPost, path: "/api/wizard", allow: http.MethodGet},
		{method: http.MethodGet, path: "/api/runs", allow: http.MethodPost},
		{method: http.MethodDelete, path: "/api/runs/" + run.ID, allow: "GET, PATCH"},
	}
	for _, tt := range methodTests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			response := performRequest(api, tt.method, tt.path, nil)
			assertJSONResponse(t, response, http.StatusMethodNotAllowed)
			if got := response.Header().Get("Allow"); got != tt.allow {
				t.Fatalf("Allow = %q, want %q", got, tt.allow)
			}
		})
	}
}

func TestPatchMissingRun(t *testing.T) {
	_, api := testAPI()
	response := performRequest(api, http.MethodPatch, "/api/runs/missing", []byte(`{}`))
	assertJSONResponse(t, response, http.StatusNotFound)
}

func testAPI() (wizard.Document, http.Handler) {
	document := wizard.Document{
		Pages: []wizard.Page{
			{
				Nodes: []wizard.Node{
					{Type: "task", TaskID: "prepare-room", CheckedByDefault: false},
				},
			},
			{
				Nodes: []wizard.Node{
					{Type: "task", TaskID: "confirm-copy", CheckedByDefault: true},
				},
			},
		},
	}
	store := runstate.NewStore(document)
	return document, New(document, store, testFeedbackURL)
}

func createRun(t *testing.T, api http.Handler) runstate.Run {
	t.Helper()
	response := performRequest(api, http.MethodPost, "/api/runs", nil)
	assertJSONResponse(t, response, http.StatusCreated)
	var run runstate.Run
	decodeResponse(t, response, &run)
	return run
}

func performRequest(api http.Handler, method, path string, body []byte) *httptest.ResponseRecorder {
	var requestBody *bytes.Reader
	if body == nil {
		requestBody = bytes.NewReader(nil)
	} else {
		requestBody = bytes.NewReader(body)
	}
	request := httptest.NewRequest(method, path, requestBody)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, request)
	return response
}

func assertJSONResponse(t *testing.T, response *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if response.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, wantStatus, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want JSON", got)
	}
}

func decodeResponse(t *testing.T, response *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(response.Body).Decode(dst); err != nil {
		t.Fatalf("decode response: %v; body = %s", err, response.Body.String())
	}
}
