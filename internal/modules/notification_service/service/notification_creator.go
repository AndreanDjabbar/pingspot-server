package service

import (
	"context"
	"fmt"
	"strconv"
	outbox "pingspot/internal/infrastructure/outbox/service"
	"pingspot/internal/task"

	"gorm.io/gorm"
)

func (s *NotificationService) NotifyReportFollowers(
	ctx context.Context,
	tx *gorm.DB,
	reportAuthorID uint,
	actorID uint,
	eventType string,
	payload task.CreateNotificationPayload,
) error {
	followers, err := s.socialReader.GetFollowersIDsByUserID(ctx, reportAuthorID)
	if err != nil {
		return fmt.Errorf("get report author's followers: %w", err)
	}

	followerIDs := make([]uint, 0, len(followers))
	for _, followerID := range followers {
		if followerID != actorID {
			followerIDs = append(followerIDs, followerID)
		}
	}

	return outbox.CreateNotificationEvents(
		ctx,
		s.outboxRepo.WithTX(tx),
		eventType,
		followerIDs,
		payload,
	)
}

func (s *NotificationService) NotifyUsers(
	ctx context.Context,
	tx *gorm.DB,
	eventType string,
	userIDs []uint,
	payload task.CreateNotificationPayload,
) error {
	return outbox.CreateNotificationEvents(
		ctx,
		s.outboxRepo.WithTX(tx),
		eventType,
		userIDs,
		payload,
	)
}

func (s *NotificationService) NotifyReportResolved(
	ctx context.Context,
	tx *gorm.DB,
	reportID uint,
	reportAuthorID uint,
	reportTitle string,
) error {
	reportIDString := strconv.FormatUint(uint64(reportID), 10)
	return s.NotifyReportFollowers(
		ctx,
		tx,
		reportAuthorID,
		0,
		task.NotificationReportResolved,
		task.CreateNotificationPayload{
			Title:       "Report resolved",
			Description: fmt.Sprintf("The report %q has been resolved.", reportTitle),
			EntityID:    &reportIDString,
			EntityType:  task.NotificationEntityTypeReport,
			Category:    task.NotificationCategoryReport,
			Type:        task.NotificationTypeInfo,
		},
	)
}