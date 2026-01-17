package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"
)

const baseURL = "http://localhost:8080"

// Models for decoding responses (simplified)
type Event struct {
	ID int `json:"id"`
}

type Ticket struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

type ReservationRequest struct {
	TicketID string `json:"ticket_id"`
	UserID   string `json:"user_id"`
}

type ReservationResponse struct {
	TicketID string `json:"ticket_id"`
	Status   string `json:"status"`
}

type ConfirmationRequest struct {
	TicketID     string `json:"ticket_id"`
	UserID       string `json:"user_id"`
	PaymentToken string `json:"payment_token"`
}

func TestEndToEndFlow(t *testing.T) {
	// 1. Search Events
	resp, err := http.Get(baseURL + "/events")
	if err != nil {
		t.Fatalf("Failed to get events: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}

	var events []Event
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		t.Fatalf("Failed to decode events: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("No events found")
	}
	eventID := events[0].ID

	// 2. Get Tickets for Event
	resp, err = http.Get(fmt.Sprintf("%s/tickets?event_id=%d", baseURL, eventID))
	if err != nil {
		t.Fatalf("Failed to get tickets: %v", err)
	}
	defer resp.Body.Close()

	var tickets []Ticket
	if err := json.NewDecoder(resp.Body).Decode(&tickets); err != nil {
		t.Fatalf("Failed to decode tickets: %v", err)
	}
	if len(tickets) == 0 {
		t.Fatal("No tickets found")
	}

	// Find an available ticket
	var targetTicket Ticket
	found := false
	for _, tkt := range tickets {
		if tkt.Status == "AVAILABLE" {
			targetTicket = tkt
			found = true
			break
		}
	}
	if !found {
		t.Fatal("No available tickets found")
	}

	// 3. Reserve Ticket
	userID := "user-123"
	reqBody, _ := json.Marshal(ReservationRequest{
		TicketID: fmt.Sprintf("%d", targetTicket.ID),
		UserID:   userID,
	})
	resp, err = http.Post(baseURL+"/bookings/reserve", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatalf("Failed to reserve ticket: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status 200 for reservation, got %d. Body: %s", resp.StatusCode, string(body))
	}

	// 4. Confirm Booking
	confirmBody, _ := json.Marshal(ConfirmationRequest{
		TicketID:     fmt.Sprintf("%d", targetTicket.ID),
		UserID:       userID,
		PaymentToken: "tok_visa",
	})
	resp, err = http.Post(baseURL+"/bookings/confirm", "application/json", bytes.NewBuffer(confirmBody))
	if err != nil {
		t.Fatalf("Failed to confirm booking: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status 200 for confirmation, got %d. Body: %s", resp.StatusCode, string(body))
	}
}

func TestConcurrentBooking(t *testing.T) {
	// Find another available ticket
	resp, err := http.Get(baseURL + "/tickets?event_id=1")
	if err != nil {
		t.Fatalf("Failed to get tickets: %v", err)
	}
	defer resp.Body.Close()

	var tickets []Ticket
	json.NewDecoder(resp.Body).Decode(&tickets)
	
	var targetTicket Ticket
	found := false
	for _, tkt := range tickets {
		if tkt.Status == "AVAILABLE" {
			targetTicket = tkt
			found = true
			break
		}
	}
	if !found {
		t.Skip("No available tickets for concurrent test")
	}

	var wg sync.WaitGroup
	wg.Add(2)

	results := make(chan int, 2)

	// User A
	go func() {
		defer wg.Done()
		reqBody, _ := json.Marshal(ReservationRequest{
			TicketID: fmt.Sprintf("%d", targetTicket.ID),
			UserID:   "user-A",
		})
		resp, err := http.Post(baseURL+"/bookings/reserve", "application/json", bytes.NewBuffer(reqBody))
		if err != nil {
			results <- 500
			return
		}
		defer resp.Body.Close()
		results <- resp.StatusCode
	}()

	// User B
	go func() {
		defer wg.Done()
		// Small delay to ensure they hit somewhat simultaneously but processed concurrently
		time.Sleep(10 * time.Millisecond) 
		reqBody, _ := json.Marshal(ReservationRequest{
			TicketID: fmt.Sprintf("%d", targetTicket.ID),
			UserID:   "user-B",
		})
		resp, err := http.Post(baseURL+"/bookings/reserve", "application/json", bytes.NewBuffer(reqBody))
		if err != nil {
			results <- 500
			return
		}
		defer resp.Body.Close()
		results <- resp.StatusCode
	}()

	wg.Wait()
	close(results)

	successCount := 0
	conflictCount := 0

	for code := range results {
		if code == 200 {
			successCount++
		} else if code == 409 {
			conflictCount++
		}
	}

	if successCount != 1 {
		t.Errorf("Expected exactly 1 successful reservation, got %d", successCount)
	}
	if conflictCount != 1 {
		t.Errorf("Expected exactly 1 conflict (409), got %d", conflictCount)
	}
}
