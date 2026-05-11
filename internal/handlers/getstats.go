package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := strings.Split(r.URL.Path, "/")
	code := path[len(path)-1]

	statsModel, err := h.service.GetStats(code)
	if err != nil {
		http.Error(w, "stats not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(statsModel)
}
