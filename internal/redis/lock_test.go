package redis

// This file tests the distributed locking mechanism using redismock.
// redismock is similar to go-sqlmock but for Redis -- it intercepts Redis commands
// and returns pre-configured responses, so tests run without a real Redis server.

import (
	"context"
	"testing"
	"time"

	// redismock provides a mock Redis client that records expected commands and
	// verifies they're called correctly. It supports all standard Redis commands
	// (SET, GET, DEL, SetNX, etc.).
	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
)

// TestAcquireLock tests both the success and conflict paths of lock acquisition.
//
// This test demonstrates testing two scenarios in a single test function. Go doesn't
// require one-assertion-per-test; it's common to test related scenarios together.
// For more complex cases, you might use "table-driven tests" with t.Run() subtests.
func TestAcquireLock(t *testing.T) {
	// redismock.NewClientMock returns:
	//   - db: a *redis.Client backed by the mock (works with NewLocker)
	//   - mock: the controller for setting expectations
	db, mock := redismock.NewClientMock()
	locker := NewLocker(db)

	key := "ticket_lock:1"
	userID := "user_123"
	ttl := 10 * time.Minute

	// Success case: SetNX returns true, meaning the key was set (lock acquired).
	// ExpectSetNX sets up the expectation, and SetVal(true) configures the return value.
	mock.ExpectSetNX(key, userID, ttl).SetVal(true)

	err := locker.AcquireLock(context.Background(), key, userID, ttl)
	assert.NoError(t, err)

	// Conflict case: SetNX returns false, meaning the key already exists (lock held
	// by another user). The locker should return a "lock already held" error.
	mock.ExpectSetNX(key, userID, ttl).SetVal(false)
	err = locker.AcquireLock(context.Background(), key, userID, ttl)
	assert.Error(t, err)
	assert.Equal(t, "lock already held", err.Error())

	// Verify all expected Redis commands were actually called. This catches bugs where
	// the code might skip a Redis call or call a different command than expected.
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestReleaseLock verifies that releasing a lock calls the Redis DEL command.
func TestReleaseLock(t *testing.T) {
	db, mock := redismock.NewClientMock()
	locker := NewLocker(db)

	key := "ticket_lock:1"

	// ExpectDel sets up the expectation for a DEL command. SetVal(1) means 1 key
	// was deleted (the lock existed and was removed).
	mock.ExpectDel(key).SetVal(1)

	err := locker.ReleaseLock(context.Background(), key)
	assert.NoError(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}
