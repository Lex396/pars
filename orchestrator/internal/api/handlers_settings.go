package api

import (
	"net/http"
	"strconv"

	"parser/shared/logger"
	sharedStorage "parser/shared/storage"

	"github.com/gorilla/mux"
)

type SaveSiteSettingsRequest struct {
	Site          sharedStorage.Site            `json:"site"`
	RequestPeriod []sharedStorage.RequestPeriod `json:"request_period"`
	SiteRequests  []sharedStorage.SiteRequest   `json:"site_requests"`
	Patterns      []sharedStorage.Pattern       `json:"patterns"`
}

// GET /api/settings/sites
func (h *Handler) GetSites(w http.ResponseWriter, r *http.Request) {
	sites, err := h.service.GetSites(r.Context())
	if err != nil {
		logger.ErrorMsg("GetSites failed", err)
		writeError(w, http.StatusInternalServerError, "failed to load sites: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sites)
}

// GET /api/settings/brands
func (h *Handler) GetBrands(w http.ResponseWriter, r *http.Request) {
	brands, err := h.service.GetBrands(r.Context())
	if err != nil {
		logger.ErrorMsg("GetBrands failed", err)
		writeError(w, http.StatusInternalServerError, "failed to load brands: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, brands)
}

// POST /api/settings/site
func (h *Handler) SaveSiteSettings(w http.ResponseWriter, r *http.Request) {
	var input SaveSiteSettingsRequest

	if err := decodeJSON(r, &input); err != nil {
		logger.ErrorMsg("SaveSiteSettings: invalid json", err)
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	created, err := h.service.SaveSiteSettings(
		r.Context(),
		input.Site,
		input.RequestPeriod,
		input.SiteRequests,
		input.Patterns,
	)
	if err != nil {
		logger.ErrorMsg("SaveSiteSettings failed", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// GET /api/settings/site/{id}
func (h *Handler) GetSite(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	row, err := h.service.GetSiteSettings(r.Context(), id)
	if err != nil {
		logger.ErrorMsg("GetSiteSettings failed", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if row == nil {
		writeError(w, http.StatusNotFound, "site not found")
		return
	}

	writeJSON(w, http.StatusOK, row)
}

// PUT /api/settings/site/{id}
func (h *Handler) UpdateSite(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	siteID, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid site id")
		return
	}

	var input SaveSiteSettingsRequest
	if err := decodeJSON(r, &input); err != nil {
		logger.ErrorMsg("UpdateSite: invalid json", err)
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	input.Site.ID = siteID

	for i := range input.RequestPeriod {
		if input.RequestPeriod[i].SiteNameID == 0 {
			input.RequestPeriod[i].SiteNameID = siteID
		}
	}
	for i := range input.SiteRequests {
		if input.SiteRequests[i].SiteNameID == 0 {
			input.SiteRequests[i].SiteNameID = siteID
		}
	}
	for i := range input.Patterns {
		if input.Patterns[i].SiteNameID == 0 {
			input.Patterns[i].SiteNameID = siteID
		}
	}

	if err := h.service.UpdateSiteSettings(r.Context(), input.Site, input.RequestPeriod, input.SiteRequests, input.Patterns); err != nil {
		logger.ErrorMsg("UpdateSite failed", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	row, err := h.service.GetSiteSettings(r.Context(), idStr)
	if err != nil {
		logger.ErrorMsg("GetSiteSettings after update failed", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if row == nil {
		writeError(w, http.StatusNotFound, "site not found")
		return
	}

	writeJSON(w, http.StatusOK, row)
}

// DELETE /api/settings/site/{id}
func (h *Handler) DeleteSite(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	if err := h.service.DeleteSite(r.Context(), id); err != nil {
		logger.ErrorMsg("DeleteSite failed", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// GET /api/settings/commands
func (h *Handler) GetCommands(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.GetCommands(r.Context())
	if err != nil {
		logger.ErrorMsg("GetCommands failed", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rows)
}
