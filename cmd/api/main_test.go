package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"experia/internal/workflow/ir"
	wfstore "flowforge/internal/workflow/store"
)

func TestWriteJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]string{"status": "ok"})
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("unexpected content type: %s", ct)
	}
}

func TestWorkflowDataDir(t *testing.T) {
	if got := workflowDataDir(); got == "" {
		t.Fatalf("expected non-empty data dir")
	}
}

func TestHealthzHandler(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var payload map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("unexpected payload: %#v", payload)
	}
}

func TestImportPayloadValidation(t *testing.T) {
	wf := ir.Workflow{}
	if _, err := wfstore.NewFileStore(t.TempDir()).Save(wf); err == nil {
		t.Fatalf("expected validation failure")
	}
}
