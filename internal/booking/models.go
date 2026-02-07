// Package booking implements the ticket reservation and confirmation workflow.
//
// The booking process uses a two-phase approach:
//  1. Reserve: Temporarily locks a ticket for a user (10-minute window)
//  2. Confirm: Finalizes the booking after payment processing
//
// This two-phase design is common in e-commerce: it prevents a user from paying for a
// ticket that was just sold to someone else, while also ensuring tickets aren't locked
// indefinitely if a user abandons checkout.
package booking

import "time"

// ReservationRequest is the JSON body expected by POST /bookings/reserve.
//
// In Go, request/response models are plain structs with json tags. There's no need
// for annotations like @RequestBody (Spring) or decorators (Python) -- the encoding/json
// package uses reflection to read the struct tags and map JSON fields automatically.
type ReservationRequest struct {
	TicketID string `json:"ticket_id"`
	UserID   string `json:"user_id"`
}

// ReservationResponse is returned after a successful ticket reservation.
// ExpiresAt tells the client when the reservation will auto-expire if not confirmed.
type ReservationResponse struct {
	TicketID  string    `json:"ticket_id"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"` // time.Time serializes to RFC 3339 format in JSON
}

// ConfirmationRequest is the JSON body expected by POST /bookings/confirm.
// PaymentToken would be validated by a payment service in a production system.
type ConfirmationRequest struct {
	TicketID     string `json:"ticket_id"`
	UserID       string `json:"user_id"`
	PaymentToken string `json:"payment_token"`
}

// ConfirmationResponse is returned after a booking is finalized.
type ConfirmationResponse struct {
	TicketID string `json:"ticket_id"`
	Status   string `json:"status"`
}
