package redis

import (
	"context"
	"testing"
	"time"

	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
)

func TestAcquireLock(t *testing.T) {
	db, mock := redismock.NewClientMock()
	locker := NewLocker(db)

	key := "ticket_lock:1"
	userID := "user_123"
	ttl := 10 * time.Minute

	// Success case
	mock.ExpectSetNX(key, userID, ttl).SetVal(true)
	
	err := locker.AcquireLock(context.Background(), key, userID, ttl)
	assert.NoError(t, err)

	// Conflict case
	mock.ExpectSetNX(key, userID, ttl).SetVal(false)
	err = locker.AcquireLock(context.Background(), key, userID, ttl)
	assert.Error(t, err)
	assert.Equal(t, "lock already held", err.Error())

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestReleaseLock(t *testing.T) {
	db, mock := redismock.NewClientMock()
	locker := NewLocker(db)

	key := "ticket_lock:1"

	mock.ExpectDel(key).SetVal(1)

	err := locker.ReleaseLock(context.Background(), key)
	assert.NoError(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}
