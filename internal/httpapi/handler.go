package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"workshop-wizard-demo/internal/runstate"
	"workshop-wizard-demo/internal/wizard"
)

const maxPatchBodyBytes int64 = 64 << 10

type handler struct {
	document    wizard.Document
	store       *runstate.Store
	feedbackURL string
}

// New returns the JSON API for the wizard definition and in-memory demo runs.
func New(document wizard.Document, store *runstate.Store, feedbackURL string) http.Handler {
	return &handler{
		document:    document,
		store:       store,
		feedbackURL: feedbackURL,
	}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/healthz":
		if !allowMethod(w, r, http.MethodGet) {
			return
		}
		h.health(w)
	case "/api/wizard":
		if !allowMethod(w, r, http.MethodGet) {
			return
		}
		h.getWizard(w)
	case "/api/runs":
		if !allowMethod(w, r, http.MethodPost) {
			return
		}
		h.createRun(w)
	default:
		const prefix = "/api/runs/"
		if !strings.HasPrefix(r.URL.Path, prefix) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}

		id := strings.TrimPrefix(r.URL.Path, prefix)
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusNotFound, "run not found")
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.getRun(w, id)
		case http.MethodPatch:
			h.patchRun(w, r, id)
		default:
			w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func (h *handler) health(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{Status: "ok"})
}

func (h *handler) getWizard(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, struct {
		Document    wizard.Document `json:"document"`
		FeedbackURL string          `json:"feedbackUrl"`
	}{
		Document:    h.document,
		FeedbackURL: h.feedbackURL,
	})
}

func (h *handler) createRun(w http.ResponseWriter) {
	run, err := h.store.Create()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create run")
		return
	}
	w.Header().Set("Location", "/api/runs/"+run.ID)
	writeJSON(w, http.StatusCreated, run)
}

func (h *handler) getRun(w http.ResponseWriter, id string) {
	run, err := h.store.Get(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (h *handler) patchRun(w http.ResponseWriter, r *http.Request, id string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPatchBodyBytes)

	var patch *runstate.Patch
	if err := decodeSingleJSON(r.Body, &patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if patch == nil {
		writeError(w, http.StatusBadRequest, "JSON body must be an object")
		return
	}

	run, err := h.store.Patch(id, *patch)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func decodeSingleJSON(r io.Reader, dst any) error {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return fmt.Errorf("body exceeds %d bytes", maxBytesErr.Limit)
		}
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("body must contain exactly one JSON value")
		}
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return fmt.Errorf("body exceeds %d bytes", maxBytesErr.Limit)
		}
		return err
	}
	return nil
}

func allowMethod(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method == allowed {
		return true
	}
	w.Header().Set("Allow", allowed)
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	return false
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, runstate.ErrNotFound):
		writeError(w, http.StatusNotFound, "run not found")
	case errors.Is(err, runstate.ErrInvalidPage), errors.Is(err, runstate.ErrUnknownTask):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
