package repository

import (
	"context"
	outboxModel "pingspot/internal/infrastructure/outbox/model"
	"time"

	"gorm.io/gorm"
)

type OutboxRepository interface {
	WithTX(tx *gorm.DB) OutboxRepository
	
    Create(ctx context.Context, event *outboxModel.OutboxEvent) error
    ClaimPending(ctx context.Context, limit int) ([]outboxModel.OutboxEvent, error)
    MarkPublished(ctx context.Context, eventID uint64) error
    MarkFailed(ctx context.Context, eventID uint64, message string, retryAt time.Time) error
    MarkDead(ctx context.Context, eventID uint64, message string) error
}

type outboxRepository struct {
	db *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) OutboxRepository {
	return &outboxRepository{db: db}
}

func (r *outboxRepository) WithTX(tx *gorm.DB) OutboxRepository {
	return &outboxRepository{db: tx}
}

func (r *outboxRepository) Create(
    ctx context.Context,
    event *outboxModel.OutboxEvent,
) error {
    return r.db.WithContext(ctx).Create(event).Error
}

func (r *outboxRepository) ClaimPending(
    ctx context.Context,
    limit int,
) ([]outboxModel.OutboxEvent, error) {
    var events []outboxModel.OutboxEvent

    err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        now := time.Now()
        lockedUntil := now.Add(2 * time.Minute)

        if err := tx.Raw(`
            SELECT *
            FROM outbox_events
            WHERE (
                status = ?
                AND available_at <= ?
            ) OR (
                status = ?
                AND locked_until <= ?
            )
            ORDER BY id
            LIMIT ?
            FOR UPDATE SKIP LOCKED
        `,
            outboxModel.OutboxStatusPending,
            now,
            outboxModel.OutboxStatusProcessing,
            now,
            limit,
        ).Scan(&events).Error; err != nil {
            return err
        }

        if len(events) == 0 {
            return nil
        }

        ids := make([]uint64, 0, len(events))
        for _, event := range events {
            ids = append(ids, event.ID)
        }

        return tx.Model(&outboxModel.OutboxEvent{}).
            Where("id IN ?", ids).
            Updates(map[string]any{
                "status":       outboxModel.OutboxStatusProcessing,
                "locked_until": lockedUntil,
                "attempts":     gorm.Expr("attempts + 1"),
            }).Error
    })

    return events, err
}

func (r *outboxRepository) MarkPublished(
    ctx context.Context,
    eventID uint64,
) error {
    now := time.Now()

    return r.db.WithContext(ctx).
        Model(&outboxModel.OutboxEvent{}).
        Where("id = ? AND status = ?", eventID, outboxModel.OutboxStatusProcessing).
        Updates(map[string]any{
            "status":       outboxModel.OutboxStatusPublished,
            "published_at": now,
            "locked_until": nil,
            "last_error":   nil,
        }).Error
}

func (r *outboxRepository) MarkFailed(
    ctx context.Context,
    eventID uint64,
    message string,
    retryAt time.Time,
) error {
    return r.db.WithContext(ctx).
        Model(&outboxModel.OutboxEvent{}).
        Where("id = ? AND status = ?", eventID, outboxModel.OutboxStatusProcessing).
        Updates(map[string]any{
            "status":       outboxModel.OutboxStatusPending,
            "available_at": retryAt,
            "locked_until": nil,
            "last_error":   message,
        }).Error
}

func (r *outboxRepository) MarkDead(
    ctx context.Context,
    eventID uint64,
    message string,
) error {
    return r.db.WithContext(ctx).
        Model(&outboxModel.OutboxEvent{}).
        Where("id = ? AND status = ?", eventID, outboxModel.OutboxStatusProcessing).
        Updates(map[string]any{
            "status":       outboxModel.OutboxStatusDead,
            "locked_until": nil,
            "last_error":   message,
        }).Error
}