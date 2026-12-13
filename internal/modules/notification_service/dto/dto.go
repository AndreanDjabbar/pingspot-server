package dto

import notificationModel "pingspot/internal/modules/notification_service/model"

type Notification struct {
	ID          uint   `json:"id"`
	UserID      uint   `json:"userID"`
	Type        string `json:"type"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsRead      bool   `json:"isRead"`
	ReadAt      *int64 `json:"readAt,omitempty"`
	CreatedAt   int64  `json:"createdAt"`
	EntityID   *string `json:"entityID,omitempty"`
	EntityType *string `json:"entityType,omitempty"`
}

type CreateNotification struct {
    UserID      uint
    Title       string
    Description string
    EntityID    *string
    EntityType  notificationModel.EntityType
    Category    notificationModel.NotificationCategory
    Type        notificationModel.NotificationType
}