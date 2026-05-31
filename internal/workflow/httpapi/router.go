package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"experia/internal/workflow/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) http.Handler {
	h := &Handler{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/api/workflows", h.workflows)
	mux.HandleFunc("/api/workflows/import", h.importWorkflow)
	mux.HandleFunc("/api/workflows/export/", h.exportWorkflow)
	mux.HandleFunc("/api/workflows/", h.workflowByID)
	mux.HandleFunc("/api/executions", h.executions)
	mux.HandleFunc("/api/executions/", h.executionByID)
	return withCORS(mux)
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) workflows(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	switch r.Method {
	case http.MethodGet:
		workflows, err := h.svc.ListWorkflows()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, workflows)
	case http.MethodPost:
		var wf workflowPayload
		if err := json.NewDecoder(r.Body).Decode(&wf); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json payload")
			return
		}
		saved, err := h.svc.CreateWorkflow(wf.toWorkflow())
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, saved)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) importWorkflow(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var wf workflowPayload
	if err := json.NewDecoder(r.Body).Decode(&wf); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json payload")
		return
	}
	saved, err := h.svc.ImportWorkflow(wf.toWorkflow())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (h *Handler) exportWorkflow(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/workflows/export/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "invalid workflow id")
		return
	}
	data, wfID, err := h.svc.ExportWorkflow(id)
	if err != nil {
		if service.IsNotFound(err) {
			writeError(w, http.StatusNotFound, "workflow not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=workflow-%s.json", wfID))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handler) workflowByID(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	path := strings.TrimPrefix(r.URL.Path, "/api/workflows/")
	parts := strings.Split(path, "/")
	id := parts[0]

	if len(parts) == 2 && parts[1] == "run" {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		rec, err := h.svc.RunWorkflow(r.Context(), id)
		if err != nil {
			if service.IsNotFound(err) {
				writeError(w, http.StatusNotFound, "workflow not found")
				return
			}
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, rec)
		return
	}

	if len(parts) == 2 && parts[1] == "runs" {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		records, err := h.svc.ListWorkflowRuns(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, records)
		return
	}

	switch r.Method {
	case http.MethodGet:
		wf, err := h.svc.GetWorkflow(id)
		if err != nil {
			if service.IsNotFound(err) {
				writeError(w, http.StatusNotFound, "workflow not found")
				return
			}
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, wf)
	case http.MethodPut:
		var wf workflowPayload
		if err := json.NewDecoder(r.Body).Decode(&wf); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json payload")
			return
		}
		saved, err := h.svc.UpdateWorkflow(id, wf.toWorkflow())
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, saved)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) executions(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	records, err := h.svc.ListExecutions()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (h *Handler) executionByID(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/executions/")
	rec, err := h.svc.GetExecution(id)
	if err != nil {
		if service.IsNotFound(err) {
			writeError(w, http.StatusNotFound, "execution not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rec)
}
