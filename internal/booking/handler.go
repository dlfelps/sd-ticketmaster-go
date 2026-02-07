package booking

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/user/ticketmaster/internal/redis"
)

// Handler processes HTTP requests for ticket reservation and confirmation.
//
// It depends on two interfaces: Repository for database operations and redis.Locker
// for distributed locking. Both are injected via the constructor, making this handler
// fully testable with mocks.
type Handler struct {
	repo   Repository
	locker redis.Locker
}

// NewHandler constructs a booking Handler with its dependencies.
//
// Go doesn't have overloaded constructors. When you need multiple ways to create a
// struct, the convention is NewHandler(), NewHandlerWithOptions(), etc. For complex
// configuration, the "functional options" pattern is popular (see Dave Cheney's blog).
func NewHandler(repo Repository, locker redis.Locker) *Handler {
	return &Handler{
		repo:   repo,
		locker: locker,
	}
}

// Reserve handles POST /bookings/reserve.
//
// This endpoint implements the first phase of the two-phase booking workflow:
//  1. Acquire a distributed Redis lock on the ticket (prevents double-booking)
//  2. Update the ticket status to "RESERVED" in the database
//  3. Return the reservation with a 10-minute expiry
//
// If the lock is already held (another user reserved first), return 409 Conflict.
// If the database update fails, roll back the lock to leave the system in a clean state.
func (h *Handler) Reserve(w http.ResponseWriter, r *http.Request) {
	// json.NewDecoder(r.Body).Decode(&req) reads the request body as JSON and populates
	// the struct. This is Go's standard pattern for parsing JSON request bodies.
	//
	// Key detail: Decode reads from an io.Reader (streaming), so it doesn't load the
	// entire body into memory first. For large payloads, this is more efficient than
	// ioutil.ReadAll + json.Unmarshal. For small API payloads like this, either works.
	var req ReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Build a unique lock key per ticket. Using a prefix like "ticket_lock:" creates a
	// namespace in Redis, making it easy to identify and manage lock keys (e.g., for
	// monitoring or cleanup). fmt.Sprintf is Go's equivalent of printf-style formatting.
	lockKey := fmt.Sprintf("ticket_lock:%s", req.TicketID)
	ttl := 10 * time.Minute

	// Step 1: Acquire the distributed lock.
	// This is the critical section that prevents double-booking. Redis SetNX guarantees
	// that only one caller can set this key. If two users try to reserve the same ticket
	// at the exact same time, only one will succeed -- the other gets "lock already held".
	err := h.locker.AcquireLock(r.Context(), lockKey, req.UserID, ttl)
	if err != nil {
		// Check the error message to distinguish between "expected" contention and
		// "unexpected" infrastructure failures. In production, you might use typed errors
		// or sentinel errors (e.g., var ErrLockHeld = errors.New("lock already held"))
		// instead of string comparison, which is more brittle.
		if err.Error() == "lock already held" {
			http.Error(w, "Ticket is already reserved", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Step 2: Update the database.
	// Now that we hold the lock, update the ticket status. Even though the lock prevents
	// concurrent reservations, we still need the database as the source of truth for
	// the ticket's state.
	err = h.repo.UpdateTicketStatus(r.Context(), req.TicketID, "RESERVED", req.UserID)
	if err != nil {
		// Rollback: if the database update fails, release the lock so the ticket doesn't
		// stay locked without a corresponding database reservation. This is a basic form
		// of compensating transaction -- ensuring consistency between Redis and PostgreSQL.
		h.locker.ReleaseLock(r.Context(), lockKey)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Step 3: Return the reservation details.
	// time.Now().Add(ttl) calculates the expiration timestamp. The client can display
	// a countdown timer based on this value.
	resp := ReservationResponse{
		TicketID:  req.TicketID,
		Status:    "RESERVED",
		ExpiresAt: time.Now().Add(ttl),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Confirm handles POST /bookings/confirm.
//
// This is phase 2 of the booking workflow: after the user completes payment, the ticket
// status changes from "RESERVED" to "BOOKED" and the Redis lock is released.
//
// The flow:
//  1. Update ticket status to "BOOKED" in the database
//  2. Release the Redis lock (no longer needed once the booking is finalized)
func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {
	var req ConfirmationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lockKey := fmt.Sprintf("ticket_lock:%s", req.TicketID)

	// In a real app, verify lock ownership here.
	// For PoC, we just finalize.

	// Step 1: Finalize in the database.
	err := h.repo.UpdateTicketStatus(r.Context(), req.TicketID, "BOOKED", req.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Step 2: Release the distributed lock. Since the ticket is now permanently BOOKED,
	// the lock is no longer needed. Releasing it eagerly (rather than waiting for TTL
	// expiry) is good practice -- it frees Redis memory immediately.
	h.locker.ReleaseLock(r.Context(), lockKey)

	resp := ConfirmationResponse{
		TicketID: req.TicketID,
		Status:   "BOOKED",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
