package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	notificationModel "pingspot/internal/modules/notification_service/model"
	reportModel "pingspot/internal/modules/report_service/model"
	socialRepository "pingspot/internal/modules/social_service/repository"
	outboxRepository "pingspot/internal/infrastructure/outbox/repository"
	outboxModel "pingspot/internal/infrastructure/outbox/model"
	"pingspot/internal/task"
	"strconv"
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
	report reportModel.Report,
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
	for _, followerID := range followers {
		if followerID != actorID {
			userIDs = append(userIDs, followerID)
		}
	}

	return CreateNotificationEvents(ctx, outboxRepo, eventType, userIDs, task.CreateNotificationPayload{
		Title:       title,
		Description: description,
		EntityID:    stringPtr(strconv.FormatUint(uint64(report.ID), 10)),
		EntityType:  string(notificationModel.EntityTypeReport),
		Category:    string(notificationModel.ReportNotificationCategory),
		Type:        string(notificationModel.NotificationTypeInfo),
	})
}

func stringPtr(value string) *string {
	return &value
}
