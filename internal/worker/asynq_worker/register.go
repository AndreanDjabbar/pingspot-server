package asynq_worker

import (
	notificationRepo "pingspot/internal/modules/notification_service/repository"
	"pingspot/internal/modules/notification_service/service"
	reportRepo "pingspot/internal/modules/report_service/repository"
	socialRepo "pingspot/internal/modules/social_service/repository"
	userRepo "pingspot/internal/modules/user_service/repository"
	"pingspot/internal/infrastructure/database"
	"pingspot/internal/infrastructure/redis"
	outboxRepository "pingspot/internal/infrastructure/outbox/repository"
	"pingspot/internal/task"

	"github.com/hibiken/asynq"
)

func RegisterAllHandlers(mux *asynq.ServeMux) {
	db := database.GetPostgresDB()
	rdb := redis.GetRedis()

	reportRepo := reportRepo.NewReportRepository(db)
	socialRepo := socialRepo.NewFollowRepository(db)
	userRepo := userRepo.NewUserRepository(db)
	notificationRepo := notificationRepo.NewNotificationRepository(db)
	outboxRepo := outboxRepository.NewOutboxRepository(db)
	cacheRepo := redis.NewCacheRepository(&rdb)
	
	transactionManager := database.NewTransactionManager(db)
	
	notificationService := service.NewNotificationService(transactionManager, notificationRepo, userRepo)
	taskHandler := newTaskHandler(transactionManager, cacheRepo, reportRepo, notificationRepo, socialRepo, userRepo, outboxRepo, *notificationService)

	mux.HandleFunc(task.TaskAutoResolveReport, taskHandler.autoResolveReportHandler)
	mux.HandleFunc(task.TaskCreateNotification, taskHandler.CreateNotificationHandler)
	mux.HandleFunc(task.TaskSendFollowerReportNotification, taskHandler.SendFollowerReportNotificationHandler)
	mux.HandleFunc(task.TaskSendReportCommentNotification, taskHandler.SendReportCommentNotificationHandler)
}
