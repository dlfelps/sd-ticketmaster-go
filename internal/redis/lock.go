// Package redis provides distributed locking using Redis.
//
// Distributed locks are essential when multiple instances of a service need to coordinate
// access to a shared resource. In this ticketing system, the lock prevents two users from
// reserving the same ticket simultaneously -- a classic race condition problem.
//
// This implementation uses Redis's SetNX (SET if Not eXists) command, which is atomic:
// it either sets the key and returns true, or does nothing and returns false. Combined
// with a TTL (time-to-live), this creates a simple but effective distributed lock.
package redis

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Locker defines the interface for distributed lock operations.
//
// In Go, interfaces are defined by the consumer, not the provider. This is called
// "implicit interface satisfaction" -- any type that has AcquireLock and ReleaseLock
// methods with matching signatures automatically satisfies this interface. There is no
// "implements" keyword like in Java or C#.
//
// Defining an interface here allows the booking handler to depend on the Locker
// abstraction rather than a concrete Redis implementation. In tests, you can substitute
// a mock that implements Locker without touching Redis at all.
type Locker interface {
	AcquireLock(ctx context.Context, key, value string, ttl time.Duration) error
	ReleaseLock(ctx context.Context, key string) error
}

// locker is the concrete implementation of Locker using a Redis client.
//
// Note the lowercase 'l' -- in Go, identifiers starting with a lowercase letter are
// unexported (private to the package). This means external code cannot create a locker
// directly; they must use the NewLocker constructor and interact through the Locker
// interface. This is an idiomatic encapsulation pattern in Go.
type locker struct {
	client *redis.Client
}

// NewLocker is a constructor function that returns the Locker interface, not the concrete
// *locker type. This is a key Go idiom: "accept interfaces, return interfaces" (when the
// consumer needs abstraction). By returning Locker, callers are decoupled from the
// implementation and can easily swap in alternatives (e.g., for testing).
func NewLocker(client *redis.Client) Locker {
	return &locker{client: client}
}

// AcquireLock attempts to acquire a distributed lock using Redis SetNX (SET if Not eXists).
//
// Parameters:
//   - ctx: Go's context.Context is passed through the call chain to support cancellation
//     and timeouts. If the HTTP request is cancelled, the context propagates that signal
//     all the way down to the Redis call, preventing wasted work.
//   - key: The lock identifier (e.g., "ticket_lock:42"). Using a key per resource means
//     locks are granular -- locking ticket 42 doesn't block ticket 43.
//   - value: Stored with the lock (typically the user ID). Useful for debugging and for
//     verifying lock ownership before release in production systems.
//   - ttl: How long the lock lives before Redis automatically deletes it. This prevents
//     deadlocks: if a server crashes while holding a lock, the TTL ensures the lock
//     eventually expires and the ticket becomes available again.
//
// The method uses a pointer receiver (l *locker) -- this is Go's way of defining methods
// on a struct. Pointer receivers can modify the receiver and avoid copying the struct
// on each call. For types that wrap a client/connection, pointer receivers are standard.
func (l *locker) AcquireLock(ctx context.Context, key, value string, ttl time.Duration) error {
	// SetNX is atomic in Redis: it sets the key only if it doesn't already exist.
	// This atomicity is what makes it safe for distributed locking -- even if two
	// servers call SetNX at the exact same nanosecond, Redis guarantees only one
	// will succeed. The .Result() call returns (bool, error), following the go-redis
	// library's fluent API pattern.
	success, err := l.client.SetNX(ctx, key, value, ttl).Result()
	if err != nil {
		return err
	}
	if !success {
		// The key already exists, meaning another user holds the lock on this ticket.
		// Returning a specific error message lets the caller distinguish between
		// "lock contention" (expected, return 409 Conflict) and "Redis is down"
		// (unexpected, return 500 Internal Server Error).
		return errors.New("lock already held")
	}
	return nil
}

// ReleaseLock removes the lock from Redis, allowing other users to acquire it.
//
// The Del command deletes one or more keys. The .Err() call returns just the error,
// discarding the count of keys deleted -- we don't need to know if the key existed.
//
// Note: In a production system, you'd want to verify lock ownership before releasing
// (e.g., using a Lua script to check the value matches the holder). Without this check,
// User A could accidentally release User B's lock if User A's lock expired and User B
// acquired it in the meantime.
func (l *locker) ReleaseLock(ctx context.Context, key string) error {
	return l.client.Del(ctx, key).Err()
}
