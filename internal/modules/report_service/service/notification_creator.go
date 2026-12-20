package service

import (
	"context"
	"pingspot/internal/task"

	"gorm.io/gorm"
)

type NotificationCreator interface {
	NotifyReportFollowers(
		ctx context.Context,
		tx *gorm.DB,
		reportAuthorID uint,
		actorID uint,
		eventType string,
		payload task.CreateNotificationPayload,
	) error
	NotifyUsers(
		ctx context.Context,
		tx *gorm.DB,
		eventType string,
		userIDs []uint,
		payload task.CreateNotificationPayload,
	) error
	NotifyReportResolved(
		ctx context.Context,
		tx *gorm.DB,
		reportID uint,
		reportAuthorID uint,
		reportTitle string,
	) error
}
