package bootstrap

import (
	"pingspot/internal/infrastructure/database"
	outboxRepository "pingspot/internal/infrastructure/outbox/repository"
	authHandler "pingspot/internal/modules/auth_service/handler"
	authService "pingspot/internal/modules/auth_service/service"
	notificationHandler "pingspot/internal/modules/notification_service/handler"
	notificationRepository "pingspot/internal/modules/notification_service/repository"
	notificationService "pingspot/internal/modules/notification_service/service"
	reportHandler "pingspot/internal/modules/report_service/handler"
	reportRepository "pingspot/internal/modules/report_service/repository"
	reportService "pingspot/internal/modules/report_service/service"
	socialHandler "pingspot/internal/modules/social_service/handler"
	socialRepository "pingspot/internal/modules/social_service/repository"
	socialService "pingspot/internal/modules/social_service/service"
	userHandler "pingspot/internal/modules/user_service/handler"
	userRepository "pingspot/internal/modules/user_service/repository"
	userService "pingspot/internal/modules/user_service/service"
	taskService "pingspot/internal/task"
	asynqWorker "pingspot/internal/worker/asynq_worker"
	cronWorker "pingspot/internal/worker/cron_worker"

	redisInfra "pingspot/internal/infrastructure/redis"
	idempotentRepository "pingspot/internal/infrastructure/idempotency/repository"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"gorm.io/gorm"
)

type Dependencies struct {
	AuthHandler         *authHandler.AuthHandler
	UserHandler         *userHandler.UserHandler
	SocialHandler       *socialHandler.SocialHandler
	ReportHandler       *reportHandler.ReportHandler
	NotificationHandler *notificationHandler.NotificationHandler
	TaskHandler         *asynqWorker.TaskHandler
	CronHandler         *cronWorker.CronHandler
	IdempotencyRepo     idempotentRepository.IdempotencyRepository
}

func NewDependencies(
	postgreDB *gorm.DB,
	redisClient *redis.UniversalClient,
	txManager database.TransactionManager,
	mongoDB *mongo.Client,
	asynqClient *asynq.Client,
) *Dependencies {
	userRepo := userRepository.NewUserRepository(postgreDB)
	userProfileRepo := userRepository.NewUserProfileRepository(postgreDB)
	userSessionRepo := userRepository.NewUserSessionRepository(postgreDB)

	followRepo := socialRepository.NewFollowRepository(postgreDB)

	outboxRepo := outboxRepository.NewOutboxRepository(postgreDB)

	reportRepo := reportRepository.NewReportRepository(postgreDB)
	reportLocationRepo := reportRepository.NewReportLocationRepository(postgreDB)
	reportImageRepo := reportRepository.NewReportImageRepository(postgreDB)
	reportCommentRepo := reportRepository.NewReportCommentRepository(mongoDB)
	reportReactionRepo := reportRepository.NewReportReactionRepository(postgreDB)
	reportProgressRepo := reportRepository.NewReportProgressRepository(postgreDB)
	reportVoteRepo := reportRepository.NewReportVoteRepository(postgreDB)
	reportSavedRepo := reportRepository.NewReportSavedRepository(postgreDB)

	notificationRepo := notificationRepository.NewNotificationRepository(postgreDB)

	redisRepo := redisInfra.NewCacheRepository(redisClient)
	idempotencyRepo := idempotentRepository.NewIdempotencyRepository(postgreDB)

	taskServ := taskService.NewTaskService(asynqClient)
	userServ := userService.NewUserService(txManager, userRepo, userProfileRepo, userSessionRepo)
	authServ := authService.NewAuthService(userServ, userServ, redisRepo)
	socialServ := socialService.NewSocialService(txManager, followRepo, userServ, outboxRepo)
	notificationServ := notificationService.NewNotificationService(txManager, notificationRepo, userServ, outboxRepo, socialServ)
	reportServ := reportService.NewreportService(
		txManager,
		reportRepo,
		reportLocationRepo, 
		reportReactionRepo,
		reportImageRepo,
		userServ,
		reportProgressRepo,
		reportVoteRepo,
		taskServ,
		reportCommentRepo,
		reportSavedRepo,
		notificationServ,
	)

	authH := authHandler.NewAuthHandler(authServ)
	userH := userHandler.NewUserHandler(userServ)
	socialH := socialHandler.NewSocialHandler(socialServ)
	reportH := reportHandler.NewReportHandler(reportServ)
	notificationH := notificationHandler.NewNotificationHandler(notificationServ)
	taskH := asynqWorker.NewTaskHandler(
		redisRepo,
		reportServ,
		socialServ,
		userServ,
		notificationServ,
	)
	cronH := cronWorker.NewCronHandler(reportServ, userServ, taskServ)

	return &Dependencies{
		AuthHandler:         authH,
		UserHandler:         userH,
		SocialHandler:       socialH,
		ReportHandler:       reportH,
		NotificationHandler: notificationH,
		TaskHandler:         taskH,
		CronHandler:         cronH,
		IdempotencyRepo:     idempotencyRepo,
	}
}
