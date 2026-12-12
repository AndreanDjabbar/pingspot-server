package model

type NotificationType string

const (
	NotificationTypeInfo    NotificationType = "INFO"
	NotificationTypeWarning NotificationType = "WARNING"
	NotificationTypeError   NotificationType = "ERROR"
)

type NotificationCategory string

const (
	GeneralNotificationCategory NotificationCategory = "GENERAL"
	ReportNotificationCategory  NotificationCategory = "REPORT"
	UserNotificationCategory    NotificationCategory = "USER"
)

type EntityType string

const (
	EntityTypeReport EntityType = "REPORT"
	EntityTypeUser   EntityType = "USER"
	EntityTypeComment EntityType = "COMMENT"
)

func EntityTypePtrOrNil(entityType EntityType) *EntityType {
	if entityType == "" {
		return nil
	}
	return &entityType
}