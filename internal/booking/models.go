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

type ConfirmationRequest struct {
	TicketID     string `json:"ticket_id"`
	UserID       string `json:"user_id"`
	PaymentToken string `json:"payment_token"`
}

type ConfirmationResponse struct {
	TicketID string `json:"ticket_id"`
	Status   string `json:"status"`
}
