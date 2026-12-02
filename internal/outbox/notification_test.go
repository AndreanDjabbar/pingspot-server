package outbox

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"pingspot/internal/model"
	"pingspot/internal/repository"
	"pingspot/internal/task"

	"gorm.io/gorm"
)

type notificationOutboxRepository struct {
	events []model.OutboxEvent
}

func (r *notificationOutboxRepository) WithTX(*gorm.DB) repository.OutboxRepository {
	return r
}

func (r *notificationOutboxRepository) Create(_ context.Context, event *model.OutboxEvent) error {
	r.events = append(r.events, *event)
	return nil
}

func (*notificationOutboxRepository) ClaimPending(context.Context, int) ([]model.OutboxEvent, error) {
	return nil, nil
}

func (*notificationOutboxRepository) MarkPublished(context.Context, uint64) error {
	return nil
}

func (*notificationOutboxRepository) MarkFailed(context.Context, uint64, string, time.Time) error {
	return nil
}

func (*notificationOutboxRepository) MarkDead(context.Context, uint64, string) error {
	return nil
}

func TestCreateNotificationEventsCreatesOneEventPerUniqueRecipient(t *testing.T) {
	repo := &notificationOutboxRepository{}
	err := CreateNotificationEvents(context.Background(), repo, task.NotificationFollowCreated, []uint{7, 7, 0, 9}, task.CreateNotificationPayload{
		Title:      "New follower",
		EntityType: model.EntityTypeUser,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.events) != 2 {
		t.Fatalf("got %d events, want 2", len(repo.events))
	}

	for i, expectedUserID := range []uint{7, 9} {
		var payload task.CreateNotificationPayload
		if err := json.Unmarshal(repo.events[i].Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if repo.events[i].EventType != task.NotificationFollowCreated {
			t.Errorf("event type = %q, want %q", repo.events[i].EventType, task.NotificationFollowCreated)
		}
		if payload.UserID != expectedUserID {
			t.Errorf("recipient = %d, want %d", payload.UserID, expectedUserID)
		}
		if repo.events[i].Status != model.OutboxStatusPending {
			t.Errorf("event status = %q, want pending", repo.events[i].Status)
		}
	}
}

type notificationTaskRecorder struct {
	eventID uint64
	payload task.CreateNotificationPayload
}

func (*notificationTaskRecorder) AutoResolveReportTask(uint) error { return nil }

func (*notificationTaskRecorder) CreateNotificationTask(uint, string, string, *string, model.EntityType, model.NotificationCategory, model.NotificationType) error {
	return nil
}

func (r *notificationTaskRecorder) EnqueueNotificationTask(_ context.Context, eventID uint64, payload task.CreateNotificationPayload) error {
	r.eventID = eventID
	r.payload = payload
	return nil
}

func (*notificationTaskRecorder) SendFollowerReportNotificationTask(model.Report, model.User) error {
	return nil
}

func (*notificationTaskRecorder) SendReportCommentNotificationTask(model.Report, model.ReportComment, model.User) error {
	return nil
}

func TestDispatchRecognizesNotificationOutboxEventTypes(t *testing.T) {
	eventTypes := []string{
		task.NotificationFollowCreated,
		task.NotificationReportCreated,
		task.NotificationCommentCreated,
		task.NotificationCommentReplied,
		task.NotificationReportStatusChanged,
		task.NotificationReportResolved,
	}
	payload := task.CreateNotificationPayload{UserID: 42, Title: "Test"}
	encodedPayload, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	recorder := &notificationTaskRecorder{}
	service := &outboxService{tasksService: recorder}
	for _, eventType := range eventTypes {
		if err := service.dispatchEvent(context.Background(), model.OutboxEvent{
			ID:        123,
			EventType: eventType,
			Payload:   encodedPayload,
		}); err != nil {
			t.Errorf("dispatch %q: %v", eventType, err)
			continue
		}
		if recorder.eventID != 123 || recorder.payload.UserID != payload.UserID {
			t.Errorf("dispatch %q did not enqueue expected event and payload", eventType)
		}
	}
}
