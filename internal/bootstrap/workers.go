package bootstrap

import (
	"pingspot/internal/task"

	"github.com/hibiken/asynq"
)

func RegisterWorkerHandlers(mux *asynq.ServeMux, deps *Dependencies) {
	mux.HandleFunc(task.TaskAutoResolveReport, deps.TaskHandler.AutoResolveReportHandler)
	mux.HandleFunc(task.TaskCreateNotification, deps.TaskHandler.CreateNotificationHandler)
	mux.HandleFunc(task.TaskSendFollowerReportNotification, deps.TaskHandler.SendFollowerReportNotificationHandler)
	mux.HandleFunc(task.TaskSendReportCommentNotification, deps.TaskHandler.SendReportCommentNotificationHandler)
}
