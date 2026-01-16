package booking

import "time"

type ReservationRequest struct {
	TicketID string `json:"ticket_id"`
	UserID   string `json:"user_id"`
}

type ReservationResponse struct {
	TicketID  string    `json:"ticket_id"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
}
