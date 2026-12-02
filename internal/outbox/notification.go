package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	socialRepository "pingspot/internal/domain/social_service/repository"
	"pingspot/internal/model"
	"pingspot/internal/repository"
	"pingspot/internal/task"
)

func CreateNotificationEvents(
	ctx context.Context,
	outboxRepo repository.OutboxRepository,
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

		event := model.OutboxEvent{
			EventType:   eventType,
			Payload:     data,
			Status:      model.OutboxStatusPending,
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
	outboxRepo repository.OutboxRepository,
	followRepo socialRepository.FollowRepository,
	report model.Report,
	actorID uint,
	eventType string,
	title string,
	description string,
) error {
	followers, err := followRepo.GetFollowersByUserID(ctx, report.UserID)
	if err != nil {
		return fmt.Errorf("get report author's followers: %w", err)
	}

	userIDs := make([]uint, 0, len(followers))
	for _, follower := range followers {
		if follower != nil && follower.ID != actorID {
			userIDs = append(userIDs, follower.ID)
		}
	}

	return CreateNotificationEvents(ctx, outboxRepo, eventType, userIDs, task.CreateNotificationPayload{
		Title:       title,
		Description: description,
		EntityID:    stringPtr(strconv.FormatUint(uint64(report.ID), 10)),
		EntityType:  model.EntityTypeReport,
		Category:    model.ReportNotificationCategory,
		Type:        model.NotificationTypeInfo,
	})
}

func stringPtr(value string) *string {
	return &value
}
