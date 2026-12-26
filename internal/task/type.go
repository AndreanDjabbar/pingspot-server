package task

const (
	TaskAutoResolveReport    = "report:auto_resolve_report"
	TaskAutoResolveReports   = "task:auto_resolve_reports"
	TaskRecalculateVoteCount = "report:recalculate_votes"
	TaskSendProgressReminder = "report:send_progress_reminder"

	TaskSendWelcomeEmail               = "email:send_welcome"
	TaskSendNotificationEmail          = "email:send_notification"
	TaskSendFollowerReportNotification = "email:send_follower_report_notification"
	TaskSendReportCommentNotification  = "email:send_report_comment_notification"

	TaskCleanupInactiveUsers = "user:cleanup_inactive"

	TaskCreateNotification = "notification:create_notification"

	NotificationFollowCreated       = "notification.follow.created"
	NotificationReportCreated       = "notification.report.created"
	NotificationCommentCreated      = "notification.comment.created"
	NotificationCommentReplied      = "notification.comment.replied"
	NotificationReportStatusChanged = "notification.report.status_changed"
	NotificationReportResolved      = "notification.report.resolved"
)
