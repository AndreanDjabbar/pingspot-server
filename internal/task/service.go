package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"pingspot/internal/logger"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

type TaskService interface {
	AutoResolveReportTask(reportID uint) error
	CreateNotificationTask(payload CreateNotificationPayload) error
	EnqueueNotificationTask(ctx context.Context, eventID uint64, payload CreateNotificationPayload) error
	SendFollowerReportNotificationTask(payload SendFollowerReportNotificationPayload) error
	SendReportCommentNotificationTask(payload SendReportCommentNotificationPayload) error
}

type taskService struct {
	client *asynq.Client
}

func NewTaskService(client *asynq.Client) TaskService {
	return &taskService{
		client: client,
	}
}

func (s *taskService) AutoResolveReportTask(reportID uint) error {
	payload, err := json.Marshal(UpdateProgressPayload{ReportID: reportID})
	if err != nil {
		return fmt.Errorf("failed to marshal auto resolve report payload: %w", err)
	}
	task := asynq.NewTask(TaskAutoResolveReport, payload)
	_, err = s.client.Enqueue(task, asynq.ProcessIn(20*time.Minute))
	if err != nil {
		return fmt.Errorf("failed to enqueue auto resolve report task: %w", err)
	}
	logger.Info("Auto resolve report task enqueued for", zap.Int("report_id", int(reportID)))
	return nil
}

func (s *taskService) CreateNotificationTask(
	input CreateNotificationPayload,
) error {
	payload, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf(
			"failed to marshal create notification payload: %w",
			err,
		)
	}

	task := asynq.NewTask(TaskCreateNotification, payload)

	_, err = s.client.Enqueue(task, asynq.ProcessIn(5*time.Second))
	if err != nil {
		return fmt.Errorf(
			"failed to enqueue create notification task: %w",
			err,
		)
	}

	logger.Info(
		"Create notification task enqueued",
		zap.Int("user_id", int(input.UserID)),
	)

	return nil
}

func (s *taskService) SendFollowerReportNotificationTask(payload SendFollowerReportNotificationPayload) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal send follower report notification payload: %w", err)
	}
	task := asynq.NewTask(TaskSendFollowerReportNotification, payloadBytes)
	_, err = s.client.Enqueue(task, asynq.ProcessIn(5*time.Second))
	if err != nil {
		return fmt.Errorf("failed to enqueue send follower report notification task: %w", err)
	}
	logger.Info("Send follower report notification task enqueued for", zap.Int("report_id", int(payload.Report.ID)))
	return nil
}

func (s *taskService) SendReportCommentNotificationTask(payload SendReportCommentNotificationPayload) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal send report comment notification payload: %w", err)
	}
	task := asynq.NewTask(TaskSendReportCommentNotification, payloadBytes)
	_, err = s.client.Enqueue(task, asynq.ProcessIn(5*time.Second))
	if err != nil {
		return fmt.Errorf("failed to enqueue send report comment notification task: %w", err)
	}
	logger.Info("Send report comment notification task enqueued for", zap.Int("report_id", int(payload.Report.ID)))
	return nil
}

func (s *taskService) EnqueueNotificationTask(
	ctx context.Context,
	eventID uint64,
	payload CreateNotificationPayload,
) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal notification payload: %w", err)
	}

	task := asynq.NewTask(TaskCreateNotification, data)

	_, err = s.client.EnqueueContext(
		ctx,
		task,
		asynq.TaskID(fmt.Sprintf("outbox-notification-%d", eventID)),
		asynq.ProcessIn(5*time.Second),
		asynq.Retention(24*time.Hour),
	)

	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to enqueue notification task: %w", err)
	}

	logger.Info(
		"Notification task enqueued from outbox",
		zap.Uint64("event_id", eventID),
		zap.Uint("user_id", payload.UserID),
	)

	return nil
}
