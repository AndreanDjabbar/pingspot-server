package asynq_worker

import (
	"context"
	"time"
)

type CacheStore interface {
	FilterByCooldown(ctx context.Context, contextType string, recipientIDs []string, sourceID string, ttl time.Duration) ([]string, error)
}
