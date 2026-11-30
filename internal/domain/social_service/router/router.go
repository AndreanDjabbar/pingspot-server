package router

import (
	"fmt"
	"pingspot/internal/domain/social_service/handler"
	socialRepository "pingspot/internal/domain/social_service/repository"
	"pingspot/internal/domain/social_service/service"
	userRepository "pingspot/internal/domain/user_service/repository"
	"pingspot/internal/infrastructure/database"
	"pingspot/internal/middleware"
	idempotentRepository "pingspot/internal/repository"
	"pingspot/internal/task"
	"pingspot/internal/util"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

func RegisterSocialRoutes(app *fiber.App) {
	db := database.GetPostgresDB()
	userRepo := userRepository.NewUserRepository(db)
	followRepo := socialRepository.NewFollowRepository(db)
	idempotencyRepo := idempotentRepository.NewIdempotencyRepository(db)
	redisAddress := fmt.Sprintf("%s:%s", util.RedisHost(), util.RedisPort())
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddress})
	tasksService := task.NewTaskService(client)
	outboxRepo := idempotentRepository.NewOutboxRepository(db)
	transactionManager := database.NewTransactionManager(db)
	
	socialService := service.NewSocialService(transactionManager, followRepo, userRepo, tasksService, outboxRepo)
	socialHandler := handler.NewSocialHandler(socialService)

	followRoute := app.Group("/pingspot/api/social/follow", middleware.ValidateAccessToken())

	followRoute.Post("/", 
	middleware.TimeoutMiddleware(10*time.Second),
	middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
		Window:      1 * time.Minute,
		MaxRequests: 50,
		KeyPrefix: "follow",
	})),  
	middleware.IdempotencyMiddleware(idempotencyRepo),
	socialHandler.FollowHandler,
	)

	followRoute.Get(
	"/:followingID/:followingType",
	middleware.TimeoutMiddleware(5*time.Second),
	middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
		Window:      1 * time.Minute,
		MaxRequests: 50,
		KeyPrefix: "get_follow_data",
	})),  
	socialHandler.GetFollowDataHandler,
	)

	connectionRoute := app.Group("/pingspot/api/social/connection", middleware.ValidateAccessToken())

	connectionRoute.Get(
	"/:userID/user/followers",
	middleware.TimeoutMiddleware(5*time.Second),
	middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
		Window:      1 * time.Minute,
		MaxRequests: 50,
		KeyPrefix: "get_user_connections_followers",
	})),  
	socialHandler.GetUserConnectionsFollowersHandler,
	)

	connectionRoute.Get(
	"/:userID/user/following",
	middleware.TimeoutMiddleware(5*time.Second),
	middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
		Window:      1 * time.Minute,
		MaxRequests: 50,
		KeyPrefix: "get_user_connections_following",
	})),  
	socialHandler.GetUserConnectionsFollowingHandler,
	)
}
