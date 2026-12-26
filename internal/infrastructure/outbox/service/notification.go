package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	outboxModel "pingspot/internal/infrastructure/outbox/model"
	outboxRepository "pingspot/internal/infrastructure/outbox/repository"
	socialRepository "pingspot/internal/modules/social_service/repository"
	"pingspot/internal/task"
	"time"
)

func CreateNotificationEvents(
	ctx context.Context,
	outboxRepo outboxRepository.OutboxRepository,
	eventType string,
	userIDs []uint,
	payload task.CreateNotificationPayload,
) error {
	seen := make(map[uint]struct{}, len(userIDs))
	for _, userID := range userIDs {
		if userID == 0 {
			continue
		}
		if _, exists := seen[userID]; exists {
			continue
		}
		seen[userID] = struct{}{}

		recipientPayload := payload
		recipientPayload.UserID = userID
		data, err := json.Marshal(recipientPayload)
		if err != nil {
			return fmt.Errorf("marshal notification payload: %w", err)
		}

		event := outboxModel.OutboxEvent{
			EventType:   eventType,
			Payload:     data,
			Status:      outboxModel.OutboxStatusPending,
			AvailableAt: time.Now(),
		}
		if err := outboxRepo.Create(ctx, &event); err != nil {
			return fmt.Errorf("create outbox event %q for user %d: %w", eventType, userID, err)
		}
	}
	return nil
}

func CreateReportFollowerNotificationEvents(
	ctx context.Context,
	outboxRepo outboxRepository.OutboxRepository,
	followRepo socialRepository.FollowRepository,
	reportAuthorID uint,
	actorID uint,
	eventType string,
	payload task.CreateNotificationPayload,
) error {
	followers, err := followRepo.GetFollowersByUserID(ctx, reportAuthorID)
	if err != nil {
		return fmt.Errorf("get report author's followers: %w", err)
	}

	userIDs := make([]uint, 0, len(followers))
	for _, followerID := range followers {
		if followerID != actorID {
			userIDs = append(userIDs, followerID)
		}
	}

	return CreateNotificationEvents(ctx, outboxRepo, eventType, userIDs, payload)
}
