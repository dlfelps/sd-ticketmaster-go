// Package tests contains end-to-end (e2e) integration tests that exercise the full
// system by making real HTTP requests to a running server.
//
// Unlike unit tests (which mock dependencies), these tests require the actual server,
// database, and Redis to be running. They validate that all components work together
// correctly. Run these tests with: go test ./tests/ -v
//
// Note: This test file is in a separate "tests" package (not "main" or "booking"),
// which is intentional. It tests the system from the outside, as an API consumer would,
// without access to internal types. The struct definitions below are duplicated
// (not imported) to keep the tests independent of internal implementation details.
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

// baseURL points to the local server. In CI, you'd typically start the server in a
// Docker container and point this to the container's address.
const baseURL = "http://localhost:8080"

// Models for decoding responses (simplified).
// These are intentionally separate from the internal models -- e2e tests should only
// depend on the public API contract (JSON shape), not internal Go types. If the API
// changes, these structs break, alerting you to a contract change.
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

// TestEndToEndFlow tests the complete happy-path booking workflow:
// 1. Browse events
// 2. View available tickets for an event
// 3. Reserve a ticket
// 4. Confirm the booking
//
// This is a sequential test that mirrors the user journey through the application.
func TestEndToEndFlow(t *testing.T) {
	// Step 1: Search Events.
	// http.Get is a convenience function from Go's standard library for simple GET
	// requests. For more control (custom headers, timeouts), use http.Client{}.
	resp, err := http.Get(baseURL + "/events")
	if err != nil {
		// t.Fatalf stops the test immediately. Use it for precondition failures where
		// continuing the test is pointless (e.g., can't reach the server).
		t.Fatalf("Failed to get events: %v", err)
	}
	// Always close response bodies to prevent resource leaks. defer ensures this
	// happens even if the test fails with t.Fatalf later.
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

	// Step 2: Get Tickets for the event.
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

	// Find an available ticket using a simple linear scan. The "comma ok" pattern
	// (found bool) is used here instead of Go's more idiomatic approach of checking
	// for a zero value, because Ticket's zero value (ID=0) could be ambiguous.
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

	// Step 3: Reserve the ticket.
	// json.Marshal converts the struct to JSON bytes. http.Post sends it as the
	// request body with the specified Content-Type.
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
		// io.ReadAll reads the entire response body, which is useful for including
		// the server's error message in the test failure output.
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status 200 for reservation, got %d. Body: %s", resp.StatusCode, string(body))
	}

	// Step 4: Confirm the booking.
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

// TestConcurrentBooking is the most important test in the suite. It verifies that the
// distributed locking mechanism prevents double-booking when two users try to reserve
// the same ticket simultaneously.
//
// This test uses goroutines (Go's lightweight threads) to simulate concurrent users.
// The expected outcome: exactly one user gets 200 OK, and the other gets 409 Conflict.
func TestConcurrentBooking(t *testing.T) {
	// Find an available ticket to use for the concurrent reservation attempt.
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
		// t.Skip marks the test as skipped (not failed). Use it when a precondition
		// isn't met but it's not an error -- e.g., no available tickets to test with.
		t.Skip("No available tickets for concurrent test")
	}

	// sync.WaitGroup is Go's mechanism for waiting on a group of goroutines to finish.
	// It's a counter: Add(n) increments by n, Done() decrements by 1, Wait() blocks
	// until the counter reaches 0. This is essential for coordinating concurrent test
	// goroutines -- without it, the test might exit before goroutines finish.
	var wg sync.WaitGroup
	wg.Add(2)

	// A buffered channel with capacity 2, used to collect results from goroutines.
	// Channels are Go's primary mechanism for communication between goroutines.
	// The buffer size of 2 matches the number of goroutines, preventing deadlock.
	results := make(chan int, 2)

	// User A's goroutine. The "go" keyword launches a function as a goroutine --
	// a lightweight concurrent execution unit managed by Go's runtime scheduler.
	// Goroutines are much cheaper than OS threads (~2KB stack vs ~1MB), so you can
	// run thousands simultaneously.
	go func() {
		// defer wg.Done() ensures the WaitGroup counter is decremented even if the
		// goroutine panics or returns early. Always defer Done() at the start.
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
		// Send the HTTP status code to the results channel. The <- operator sends
		// a value into a channel.
		results <- resp.StatusCode
	}()

	// User B's goroutine -- tries to reserve the same ticket as User A.
	go func() {
		defer wg.Done()
		// Small delay to ensure requests overlap but aren't sent in a deterministic order.
		// In real concurrency testing, you'd use more sophisticated synchronization.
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

	// Wait for both goroutines to complete, then close the channel.
	// Closing a channel signals to readers that no more values will be sent.
	// The "for code := range results" loop below will exit when the channel is closed.
	wg.Wait()
	close(results)

	successCount := 0
	conflictCount := 0

	// Range over a channel reads values until it's closed. This is a clean way to
	// drain all results without knowing the exact count upfront.
	for code := range results {
		if code == 200 {
			successCount++
		} else if code == 409 {
			conflictCount++
		}
	}

	// The core assertion: exactly one reservation should succeed and exactly one should
	// be rejected. This proves the distributed lock prevents double-booking.
	// t.Errorf (unlike t.Fatalf) records the failure but continues the test, allowing
	// both assertions to be checked.
	if successCount != 1 {
		t.Errorf("Expected exactly 1 successful reservation, got %d", successCount)
	}
	if conflictCount != 1 {
		t.Errorf("Expected exactly 1 conflict (409), got %d", conflictCount)
	}
}
