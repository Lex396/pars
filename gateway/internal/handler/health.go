package handler

import (
	"encoding/json"
	"net/http"
	"parser/shared/logger"
	"time"
)

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	logger.Debug("Health check requested")

	health := map[string]interface{}{
		"status":    "healthy",
		"service":   "gateway",
		"timestamp": time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}
