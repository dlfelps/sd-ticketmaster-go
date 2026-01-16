package booking

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/user/ticketmaster/internal/redis"
)

type Handler struct {
	repo   Repository
	locker redis.Locker
}

func NewHandler(repo Repository, locker redis.Locker) *Handler {
	return &Handler{
		repo:   repo,
		locker: locker,
	}
}

func (h *Handler) Reserve(w http.ResponseWriter, r *http.Request) {
	var req ReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lockKey := fmt.Sprintf("ticket_lock:%s", req.TicketID)
	ttl := 10 * time.Minute

	// 1. Acquire Redis Lock
	err := h.locker.AcquireLock(r.Context(), lockKey, req.UserID, ttl)
	if err != nil {
		if err.Error() == "lock already held" {
			http.Error(w, "Ticket is already reserved", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Update DB status
	err = h.repo.UpdateTicketStatus(r.Context(), req.TicketID, "RESERVED", req.UserID)
	if err != nil {
		// Rollback lock if DB fails
		h.locker.ReleaseLock(r.Context(), lockKey)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := ReservationResponse{
		TicketID:  req.TicketID,
		Status:    "RESERVED",
		ExpiresAt: time.Now().Add(ttl),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {
	var req ConfirmationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lockKey := fmt.Sprintf("ticket_lock:%s", req.TicketID)

	// In a real app, verify lock ownership here.
	// For PoC, we just finalize.

	// 1. Update DB status
	err := h.repo.UpdateTicketStatus(r.Context(), req.TicketID, "BOOKED", req.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Release Redis Lock
	h.locker.ReleaseLock(r.Context(), lockKey)

	resp := ConfirmationResponse{
		TicketID: req.TicketID,
		Status:   "BOOKED",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
