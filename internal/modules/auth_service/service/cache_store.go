package service

import (
	"context"
	"time"
)

type CacheStore interface {
	Set(ctx context.Context, key string, value any, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	SAdd(ctx context.Context, key string, members ...any) error
	Del(ctx context.Context, key string) error
	SRem(ctx context.Context, key string, members ...any) error
	TTL(ctx context.Context, key string) (time.Duration, error)
}
