package event

// This file tests the event HTTP handlers using testify mocks and httptest.
// The tests verify that:
// - Query parameters are correctly extracted and passed to the repository
// - JSON responses are properly formatted
// - HTTP status codes are correct

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository implements the event.Repository interface for testing.
//
// Note that this mock is in the same package ("package event") as the code it tests.
// Go allows test files to access unexported identifiers in the same package, which
// is why we can create a mock here that satisfies the Repository interface even though
// the concrete repository type is unexported.
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) GetEvents(ctx context.Context, category, location string) ([]Event, error) {
	args := m.Called(ctx, category, location)
	// args.Get(0) returns the first return value as interface{}, and the .([]Event)
	// is a type assertion that converts it to the expected type. Type assertions are
	// Go's way of extracting a concrete type from an interface value.
	return args.Get(0).([]Event), args.Error(1)
}

func (m *MockRepository) GetTickets(ctx context.Context, eventID int) ([]Ticket, error) {
	args := m.Called(ctx, eventID)
	return args.Get(0).([]Ticket), args.Error(1)
}

// TestGetEventsHandler verifies that the GetEvents handler correctly extracts the
// "category" query parameter and returns matching events as JSON.
func TestGetEventsHandler(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo)

	// Create test data using a struct literal with partial field initialization.
	// In Go, unspecified fields get their zero values (0, "", nil, false, etc.).
	events := []Event{
		{ID: 1, Name: "Test Event"},
	}

	// Set expectation: when GetEvents is called with category "Music" and empty
	// location, return our test events with no error.
	mockRepo.On("GetEvents", mock.Anything, "Music", "").Return(events, nil)

	req, _ := http.NewRequest("GET", "/events?category=Music", nil)
	rr := httptest.NewRecorder()

	// This test demonstrates using a ServeMux for routing, which is more realistic
	// than calling the handler directly. The ServeMux ensures the URL pattern matching
	// works correctly in addition to the handler logic.
	router := http.NewServeMux()
	router.HandleFunc("/events", handler.GetEvents)

	// ServeHTTP dispatches the request through the router, just like a real server would.
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	// json.Unmarshal deserializes the JSON response body back into Go structs.
	// This verifies that the handler produced valid, parseable JSON.
	var response []Event
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	// assert.Len checks slice length -- more readable than assert.Equal(t, 1, len(response))
	assert.Len(t, response, 1)
	assert.Equal(t, "Test Event", response[0].Name)
}

// TestGetTicketsHandler verifies that tickets are correctly retrieved for a given event ID.
func TestGetTicketsHandler(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo)

	tickets := []Ticket{
		{ID: 1, SeatNumber: "A1"},
	}

	// The event_id query parameter "1" is converted to int by strconv.Atoi in the handler,
	// so the mock expects the integer 1 (not the string "1").
	mockRepo.On("GetTickets", mock.Anything, 1).Return(tickets, nil)

	req, _ := http.NewRequest("GET", "/tickets?event_id=1", nil)
	rr := httptest.NewRecorder()

	// Here we call the handler directly (not through a ServeMux), which is simpler
	// when you don't need to test URL routing.
	handler.GetTickets(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response []Ticket
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response, 1)
	assert.Equal(t, "A1", response[0].SeatNumber)
}
