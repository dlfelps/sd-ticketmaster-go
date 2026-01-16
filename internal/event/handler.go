package event

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) GetEvents(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	location := r.URL.Query().Get("location")

	events, err := h.repo.GetEvents(r.Context(), category, location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}
