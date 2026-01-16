package booking

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockLocker struct {
	mock.Mock
}

func (m *MockLocker) AcquireLock(ctx context.Context, key, value string, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockLocker) ReleaseLock(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) UpdateTicketStatus(ctx context.Context, ticketID, status, userID string) error {
	args := m.Called(ctx, ticketID, status, userID)
	return args.Error(0)
}

func TestReserveHandler_Success(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	reqBody := ReservationRequest{
		TicketID: "1",
		UserID:   "user_123",
	}
	body, _ := json.Marshal(reqBody)

	mockLocker.On("AcquireLock", mock.Anything, "ticket_lock:1", "user_123", 10*time.Minute).Return(nil)
	mockRepo.On("UpdateTicketStatus", mock.Anything, "1", "RESERVED", "user_123").Return(nil)

	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	
	var resp ReservationResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.Equal(t, "RESERVED", resp.Status)
	assert.Equal(t, "1", resp.TicketID)
}

func TestReserveHandler_Conflict(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	reqBody := ReservationRequest{
		TicketID: "1",
		UserID:   "user_123",
	}
	body, _ := json.Marshal(reqBody)

	mockLocker.On("AcquireLock", mock.Anything, "ticket_lock:1", "user_123", 10*time.Minute).Return(errors.New("lock already held"))

	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusConflict, rr.Code)
}

func TestReserveHandler_DBError(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	reqBody := ReservationRequest{
		TicketID: "1",
		UserID:   "user_123",
	}
	body, _ := json.Marshal(reqBody)

	mockLocker.On("AcquireLock", mock.Anything, "ticket_lock:1", "user_123", 10*time.Minute).Return(nil)
	mockRepo.On("UpdateTicketStatus", mock.Anything, "1", "RESERVED", "user_123").Return(errors.New("db error"))
	mockLocker.On("ReleaseLock", mock.Anything, "ticket_lock:1").Return(nil)

	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}

func TestReserveHandler_InvalidJSON(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBufferString("invalid json"))
	rr := httptest.NewRecorder()

	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestConfirmHandler_Success(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	reqBody := ConfirmationRequest{
		TicketID:     "1",
		UserID:       "user_123",
		PaymentToken: "tok_visa",
	}
	body, _ := json.Marshal(reqBody)

	mockRepo.On("UpdateTicketStatus", mock.Anything, "1", "BOOKED", "user_123").Return(nil)
	mockLocker.On("ReleaseLock", mock.Anything, "ticket_lock:1").Return(nil)

	req, _ := http.NewRequest("POST", "/bookings/confirm", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Confirm(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	
	var resp ConfirmationResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.Equal(t, "BOOKED", resp.Status)
	assert.Equal(t, "1", resp.TicketID)
}
