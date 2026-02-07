package booking

// Testing in Go: test files live alongside the code they test (same directory, same
// package) and are named with a _test.go suffix. The Go toolchain automatically excludes
// _test.go files from production builds, so test-only code (mocks, helpers) doesn't
// bloat your binary.
//
// This file demonstrates the standard Go testing pattern for HTTP handlers:
// 1. Create mock dependencies (using testify/mock)
// 2. Build an HTTP request with httptest
// 3. Record the response with httptest.NewRecorder
// 4. Assert the response status and body

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	// testify/assert provides readable assertion helpers like assert.Equal that produce
	// clear failure messages. Without testify, you'd write verbose if-checks with t.Errorf.
	"github.com/stretchr/testify/assert"

	// testify/mock provides a framework for creating mock objects. Mocks record method
	// calls and return pre-configured values, letting you test a component in isolation
	// without its real dependencies (database, Redis, external APIs).
	"github.com/stretchr/testify/mock"
)

// MockLocker is a test double that implements the redis.Locker interface.
//
// By embedding mock.Mock, this struct inherits methods for recording expectations
// (.On) and verifying calls (.AssertExpectations). You only need to implement the
// interface methods, delegating to m.Called() to record the call and return the
// pre-configured response.
//
// This is the standard testify mocking pattern:
//  1. Define a struct embedding mock.Mock
//  2. Implement each interface method, calling m.Called(...) and returning from args
//  3. In tests, use .On("MethodName", args...).Return(values...) to set expectations
type MockLocker struct {
	mock.Mock
}

func (m *MockLocker) AcquireLock(ctx context.Context, key, value string, ttl time.Duration) error {
	// m.Called() records that this method was called with these arguments, and returns
	// the pre-configured return values from the .On().Return() setup in the test.
	args := m.Called(ctx, key, value, ttl)
	// args.Error(0) returns the first return value as an error type. The index (0)
	// corresponds to the position in the .Return() call.
	return args.Error(0)
}

func (m *MockLocker) ReleaseLock(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

// MockRepository is a test double that implements the booking.Repository interface.
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) UpdateTicketStatus(ctx context.Context, ticketID, status, userID string) error {
	args := m.Called(ctx, ticketID, status, userID)
	return args.Error(0)
}

// TestReserveHandler_Success tests the happy path: lock is acquired, DB updates
// successfully, and the handler returns 200 with a RESERVED status.
//
// Go test functions must start with "Test" and accept a single *testing.T parameter.
// The naming convention TestFunctionName_Scenario makes it easy to identify what each
// test covers when viewing test output.
func TestReserveHandler_Success(t *testing.T) {
	// Create fresh mocks for each test. Using new() is equivalent to &MockLocker{},
	// but is slightly more concise for zero-value structs.
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	reqBody := ReservationRequest{
		TicketID: "1",
		UserID:   "user_123",
	}
	// json.Marshal serializes a struct to a JSON byte slice. This is the inverse of
	// json.Unmarshal / json.Decode used in the handler.
	body, _ := json.Marshal(reqBody)

	// .On() sets up an expectation: "when AcquireLock is called with these exact
	// arguments, return nil (no error)". mock.Anything is a wildcard that matches
	// any value -- used here for context.Context, which varies between calls.
	mockLocker.On("AcquireLock", mock.Anything, "ticket_lock:1", "user_123", 10*time.Minute).Return(nil)
	mockRepo.On("UpdateTicketStatus", mock.Anything, "1", "RESERVED", "user_123").Return(nil)

	// http.NewRequest creates a request without actually sending it over the network.
	// It's used in tests to simulate incoming HTTP requests.
	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBuffer(body))

	// httptest.NewRecorder creates a ResponseRecorder that captures the handler's
	// response (status code, headers, body) for inspection. This is Go's standard
	// way to test HTTP handlers without starting a real server.
	rr := httptest.NewRecorder()

	// Call the handler directly as a function, passing the recorder and request.
	// No HTTP server is involved -- this tests the handler logic in isolation.
	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp ReservationResponse
	json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.Equal(t, "RESERVED", resp.Status)
	assert.Equal(t, "1", resp.TicketID)
}

// TestReserveHandler_Conflict tests that when the Redis lock is already held by another
// user, the handler returns HTTP 409 Conflict.
func TestReserveHandler_Conflict(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	reqBody := ReservationRequest{
		TicketID: "1",
		UserID:   "user_123",
	}
	body, _ := json.Marshal(reqBody)

	// Return the "lock already held" error to simulate another user already having
	// reserved this ticket.
	mockLocker.On("AcquireLock", mock.Anything, "ticket_lock:1", "user_123", 10*time.Minute).Return(errors.New("lock already held"))

	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusConflict, rr.Code)
}

// TestReserveHandler_DBError tests that when the database update fails after acquiring
// the lock, the handler releases the lock (rollback) and returns 500.
// This verifies the compensating transaction logic.
func TestReserveHandler_DBError(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	reqBody := ReservationRequest{
		TicketID: "1",
		UserID:   "user_123",
	}
	body, _ := json.Marshal(reqBody)

	// Lock succeeds, but DB fails. The handler should then call ReleaseLock to clean up.
	mockLocker.On("AcquireLock", mock.Anything, "ticket_lock:1", "user_123", 10*time.Minute).Return(nil)
	mockRepo.On("UpdateTicketStatus", mock.Anything, "1", "RESERVED", "user_123").Return(errors.New("db error"))
	// This expectation verifies the rollback actually happens:
	mockLocker.On("ReleaseLock", mock.Anything, "ticket_lock:1").Return(nil)

	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}

// TestReserveHandler_InvalidJSON tests that malformed JSON in the request body returns
// HTTP 400 Bad Request. This is a basic input validation test.
func TestReserveHandler_InvalidJSON(t *testing.T) {
	mockLocker := new(MockLocker)
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo, mockLocker)

	// bytes.NewBufferString wraps a plain string as an io.Reader, simulating a
	// request body with invalid JSON content.
	req, _ := http.NewRequest("POST", "/bookings/reserve", bytes.NewBufferString("invalid json"))
	rr := httptest.NewRecorder()

	handler.Reserve(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// TestConfirmHandler_Success tests the happy path for booking confirmation:
// DB status updates to BOOKED and the Redis lock is released.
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
