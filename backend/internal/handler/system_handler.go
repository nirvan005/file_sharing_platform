package handler

import (
	"encoding/json"
	"net/http"
	"os"

	"file_sharing_platform/internal/repository"
)

type SystemHandler struct {
	fileRepo repository.FileRepository
}

func NewSystemHandler(fileRepo repository.FileRepository) *SystemHandler {
	return &SystemHandler{fileRepo: fileRepo}
}

func (h *SystemHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	active, completed, totalBytes, err := h.fileRepo.GetSystemMetrics(r.Context())
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "failed to get metrics: "+err.Error())
		return
	}

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = os.Getenv("HOSTNAME")
	}
	if hostname == "" {
		hostname = "unknown-server"
	}

	response := map[string]interface{}{
		"server_id":               hostname,
		"active_transfers":        active,
		"completed_transfers":     completed,
		"total_bytes_transferred": totalBytes,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *SystemHandler) respondError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
