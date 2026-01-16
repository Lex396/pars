package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/mux"

	"parser/orchestrator/internal/api/websocket"
	"parser/orchestrator/internal/app"
	sharedModels "parser/shared/models"
)

type Handler struct {
	service *app.Service
	wsHub   *websocket.Hub
}

type TextFilterRequest struct {
	Text string `json:"text"`
}

type TextFilterResponse struct {
	Sorted    []map[string]string `json:"sorted"`
	Processed []map[string]string `json:"processed"`
}

func NewHandler(service *app.Service, hub *websocket.Hub) *Handler {
	return &Handler{
		service: service,
		wsHub:   hub,
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// POST /api/jobs
func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req sharedModels.JobRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if len(req.SiteIDs) == 0 {
		writeError(w, http.StatusBadRequest, "no sites selected")
		return
	}

	if req.Number == "" && req.URL == "" && req.Link == "" {
		writeError(w, http.StatusBadRequest, "must provide number, URL, or link")
		return
	}

	jobID, err := h.service.StartJob(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start job: "+err.Error())
		return
	}

	resp := sharedModels.JobResponse{
		JobID:  jobID,
		Status: string(sharedModels.JobStatusPending),
		WSURL:  "/ws/jobs/" + jobID,
	}

	writeJSON(w, http.StatusOK, resp)
}

// GET /api/jobs/{id}
func (h *Handler) GetJobStatus(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	status, err := h.service.GetStatus(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "job not found")
		return
	}

	resp := sharedModels.JobResponse{
		JobID:  id,
		Status: string(status),
		WSURL:  "/ws/jobs/" + id,
	}

	writeJSON(w, http.StatusOK, resp)
}

// WebSocket /ws/jobs/{id}
func (h *Handler) WebSocketJob(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	websocket.ServeWs(h.wsHub, w, r, id)
}

// POST /api/process
func (h *Handler) ProcessData(w http.ResponseWriter, r *http.Request) {
	var req TextFilterRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeJSON(w, http.StatusOK, TextFilterResponse{
			Sorted:    []map[string]string{},
			Processed: []map[string]string{},
		})
		return
	}

	sorted, processed, err := h.service.FilterText(r.Context(), req.Text)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to process text: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TextFilterResponse{
		Sorted:    sorted,
		Processed: processed,
	})
}

// POST /api/processNumber
func (h *Handler) ProcessNumber(w http.ResponseWriter, r *http.Request) {
	var req sharedModels.JobRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if len(req.SiteIDs) == 0 {
		writeError(w, http.StatusBadRequest, "no sites selected")
		return
	}
	if req.Number == "" {
		writeError(w, http.StatusBadRequest, "must provide number")
		return
	}

	jobID, err := h.service.StartJob(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start job: "+err.Error())
		return
	}

	resp := sharedModels.JobResponse{
		JobID:  jobID,
		Status: string(sharedModels.JobStatusPending),
		WSURL:  "/ws/jobs/" + jobID,
	}
	writeJSON(w, http.StatusOK, resp)
}
