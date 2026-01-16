package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type FilterRequest struct {
	Filters map[string]any `json:"filters"`
	Limit   int            `json:"limit"`
	Offset  int            `json:"offset"`
}

// GET /api/database/tables
func (h *Handler) GetTables(w http.ResponseWriter, r *http.Request) {
	tables, err := h.service.GetTables(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tables)
}

// GET /api/database/{table}
func (h *Handler) GetTableData(w http.ResponseWriter, r *http.Request) {
	table := mux.Vars(r)["table"]

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	resp, err := h.service.GetTableDataWithMeta(r.Context(), table, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// POST /api/database/{table}
func (h *Handler) AddTableRecord(w http.ResponseWriter, r *http.Request) {
	table := mux.Vars(r)["table"]

	var payload map[string]any
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	row, err := h.service.AddTableRecord(r.Context(), table, payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, row)
}

// PUT /api/database/{table}/{id}
func (h *Handler) UpdateTableRecord(w http.ResponseWriter, r *http.Request) {
	table := mux.Vars(r)["table"]
	id := mux.Vars(r)["id"]

	var payload map[string]any
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	row, err := h.service.UpdateTableRecord(r.Context(), table, id, payload)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "record not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if row == nil {
		writeError(w, http.StatusNotFound, "record not found")
		return
	}

	writeJSON(w, http.StatusOK, row)
}

// DELETE /api/database/{table}/{id}
func (h *Handler) DeleteTableRecord(w http.ResponseWriter, r *http.Request) {
	table := mux.Vars(r)["table"]
	id := mux.Vars(r)["id"]

	if err := h.service.DeleteTableRecord(r.Context(), table, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "record not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// POST /api/database/{table}/filter
func (h *Handler) FilterTableData(w http.ResponseWriter, r *http.Request) {
	table := mux.Vars(r)["table"]

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read body")
		return
	}

	var fr FilterRequest
	if err := json.Unmarshal(body, &fr); err != nil || fr.Filters == nil {
		var m map[string]any
		if err2 := json.Unmarshal(body, &m); err2 != nil {
			writeError(w, http.StatusBadRequest, "invalid json body")
			return
		}
		fr.Filters = m
		fr.Limit = 200
		fr.Offset = 0
	}

	if fr.Limit <= 0 {
		fr.Limit = 20
	}
	if fr.Offset < 0 {
		fr.Offset = 0
	}

	resp, err := h.service.FilterTableDataWithMeta(r.Context(), table, fr.Filters, fr.Limit, fr.Offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
