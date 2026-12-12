package model

import (
	"time"

	"gorm.io/datatypes"
)

type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "pending"
	OutboxStatusProcessing OutboxStatus = "processing"
	OutboxStatusPublished OutboxStatus = "published"
	OutboxStatusDead      OutboxStatus = "dead"
)

type OutboxEvent struct {
    ID          uint64         `json:"id" gorm:"primaryKey"`
    EventType   string         `json:"eventType" gorm:"not null;index:idx_outbox_event_type"`
    Payload     datatypes.JSON `json:"payload" gorm:"type:jsonb;not null"`

    Status      OutboxStatus   `json:"status" gorm:"not null;default:pending;index:idx_outbox_event_status"`
    Attempts    int            `json:"attempts" gorm:"not null;default:0"`
    AvailableAt time.Time      `json:"availableAt" gorm:"not null;index:idx_outbox_event_available_at"`
    LockedUntil *time.Time     `json:"lockedUntil"`

    PublishedAt *time.Time     `json:"publishedAt"`
    LastError   *string        `json:"lastError"`

    CreatedAt   time.Time      `json:"createdAt"`
}