package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"pingspot/internal/logger"
	"pingspot/internal/model"
	"pingspot/internal/repository"
	"pingspot/internal/task"
	"time"

	"go.uber.org/zap"
)

type OutboxService interface {
	RunOnce(ctx context.Context) error
    Run(ctx context.Context)
}

type outboxService struct {
    outboxRepo  repository.OutboxRepository
    tasksService task.TaskService
}

func NewOutboxService(
    outboxRepo repository.OutboxRepository,
    tasksService task.TaskService,
) OutboxService {
    return &outboxService{
        outboxRepo:   outboxRepo,
        tasksService: tasksService,
    }
}

func (s *outboxService) Run(ctx context.Context) {
    ticker := time.NewTicker(1 * time.Minute)
    logger.Info("Outbox dispatcher started", zap.Duration("interval", 1*time.Minute))
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return

        case <-ticker.C:
            if err := s.RunOnce(ctx); err != nil {
                logger.Error("Outbox dispatcher failed", zap.Error(err))
            }
        }
    }
}

func (s *outboxService) RunOnce(ctx context.Context) error {
    events, err := s.outboxRepo.ClaimPending(ctx, 100)
    if err != nil {
        return fmt.Errorf("claim outbox events: %w", err)
    }

    for _, event := range events {
        if err := s.dispatchEvent(ctx, event); err != nil {
            retryAt := time.Now().Add(retryDelay(event.Attempts))
            
            if event.Attempts >= 10 {
                if markErr := s.outboxRepo.MarkDead(
                    ctx, event.ID, err.Error(),
                ); markErr != nil {
                    logger.Warn("failed to mark outbox event as dead: %v", zap.Error(markErr))
                }
                continue
            }

            if markErr := s.outboxRepo.MarkFailed(
                ctx, event.ID, err.Error(), retryAt,
            ); markErr != nil {
                logger.Warn("failed to mark outbox event as failed: %v", zap.Error(markErr))
            }

            continue
        }

        if err := s.outboxRepo.MarkPublished(ctx, event.ID); err != nil {
            logger.Warn("failed to mark outbox event as published: %v", zap.Error(err))
        }
    }

    return nil
}

func retryDelay(attempt int) time.Duration {
    delay := 5 * time.Second * time.Duration(
        math.Pow(2, float64(attempt-1)),
    )

    if delay > 15*time.Minute {
        return 15 * time.Minute
    }

    return delay
}

func (s *outboxService) dispatchEvent(
    ctx context.Context,
    event model.OutboxEvent,
) error {
    switch event.EventType {
    case task.TaskCreateNotification:
        var payload task.CreateNotificationPayload

        if err := json.Unmarshal(event.Payload, &payload); err != nil {
            return fmt.Errorf("unmarshal notification payload: %w", err)
        }

        return s.tasksService.EnqueueNotificationTask(
            ctx,
            event.ID,
            payload,
        )

    default:
        return fmt.Errorf("unsupported outbox event type: %s", event.EventType)
    }
}