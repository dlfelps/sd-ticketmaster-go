package event

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) GetEvents(ctx context.Context, category, location string) ([]Event, error) {
	args := m.Called(ctx, category, location)
	return args.Get(0).([]Event), args.Error(1)
}

func (m *MockRepository) GetTickets(ctx context.Context, eventID int) ([]Ticket, error) {
	args := m.Called(ctx, eventID)
	return args.Get(0).([]Ticket), args.Error(1)
}

func TestGetEventsHandler(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo)

	events := []Event{
		{ID: 1, Name: "Test Event"},
	}

	mockRepo.On("GetEvents", mock.Anything, "Music", "").Return(events, nil)

	req, _ := http.NewRequest("GET", "/events?category=Music", nil)
	rr := httptest.NewRecorder()
	
	router := http.NewServeMux()
	router.HandleFunc("/events", handler.GetEvents)
	
	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response []Event
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response, 1)
	assert.Equal(t, "Test Event", response[0].Name)
}

func TestGetTicketsHandler(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo)

	tickets := []Ticket{
		{ID: 1, SeatNumber: "A1"},
	}

	mockRepo.On("GetTickets", mock.Anything, 1).Return(tickets, nil)

	req, _ := http.NewRequest("GET", "/tickets?event_id=1", nil)
	rr := httptest.NewRecorder()

	handler.GetTickets(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response []Ticket
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response, 1)
	assert.Equal(t, "A1", response[0].SeatNumber)
}
