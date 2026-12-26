package middleware

import (
	"context"

	idempotencyModel "pingspot/internal/infrastructure/idempotency/model"
)

type IdempotencyStore interface {
	Get(ctx context.Context, userID uint, idempotencyKey, method, route string) (*idempotencyModel.IdempotencyRecord, error)
	Create(ctx context.Context, record *idempotencyModel.IdempotencyRecord) error
	Complete(ctx context.Context, idempotencyID uint, responseStatus int, body []byte) error
	Delete(ctx context.Context, idempotencyID uint) error
}
