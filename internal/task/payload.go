package task

const (
	NotificationEntityTypeComment = "COMMENT"
	NotificationEntityTypeReport  = "REPORT"
	NotificationEntityTypeUser    = "USER"
	NotificationCategoryReport    = "REPORT"
	NotificationCategoryUser      = "USER"
	NotificationTypeInfo          = "INFO"
)

type UpdateProgressPayload struct {
	ReportID uint `json:"report_id"`
}

type CreateNotificationPayload struct {
	UserID      uint    `json:"user_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	EntityID    *string `json:"entity_id,omitempty"`
	EntityType  string  `json:"entity_type,omitempty"`
	Category    string  `json:"category,omitempty"`
	Type        string  `json:"type,omitempty"`
}

type ReportNotificationData struct {
	ID          uint   `json:"id"`
	UserID      uint   `json:"userId"`
	ReportTitle string `json:"reportTitle"`
}

type SendFollowerReportNotificationPayload struct {
	Report ReportNotificationData `json:"report"`
	UserID uint                   `json:"user_id"`
}

type SendReportCommentNotificationPayload struct {
	Report            ReportNotificationData `json:"report"`
	CommenterUsername string                 `json:"commenter_username"`
}
