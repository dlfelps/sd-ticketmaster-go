package redis

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type Locker interface {
	AcquireLock(ctx context.Context, key, value string, ttl time.Duration) error
	ReleaseLock(ctx context.Context, key string) error
}

type locker struct {
	client *redis.Client
}

func NewLocker(client *redis.Client) Locker {
	return &locker{client: client}
}

func (l *locker) AcquireLock(ctx context.Context, key, value string, ttl time.Duration) error {
	success, err := l.client.SetNX(ctx, key, value, ttl).Result()
	if err != nil {
		return err
	}
	if !success {
		return errors.New("lock already held")
	}
	return nil
}

func (l *locker) ReleaseLock(ctx context.Context, key string) error {
	return l.client.Del(ctx, key).Err()
}
