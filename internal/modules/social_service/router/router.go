package router

import (
	"pingspot/internal/modules/social_service/handler"
	socialRepository "pingspot/internal/modules/social_service/repository"
	"pingspot/internal/modules/social_service/service"
	userRepository "pingspot/internal/modules/user_service/repository"
	"pingspot/internal/infrastructure/database"
	"pingspot/internal/middleware"
	idempotentRepository "pingspot/internal/infrastructure/idempotency/repository"
	outboxRepository "pingspot/internal/infrastructure/outbox/repository"
	"time"

	"github.com/gofiber/fiber/v2"
)

func RegisterSocialRoutes(app *fiber.App) {
	db := database.GetPostgresDB()
	userRepo := userRepository.NewUserRepository(db)
	followRepo := socialRepository.NewFollowRepository(db)
	idempotencyRepo := idempotentRepository.NewIdempotencyRepository(db)
	outboxRepo := outboxRepository.NewOutboxRepository(db)
	transactionManager := database.NewTransactionManager(db)

	socialService := service.NewSocialService(transactionManager, followRepo, userRepo, outboxRepo)
	socialHandler := handler.NewSocialHandler(socialService)

	followRoute := app.Group("/pingspot/api/social/follow", middleware.ValidateAccessToken())

	followRoute.Post("/",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 50,
			KeyPrefix:   "follow",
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
			KeyPrefix:   "get_follow_data",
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
			KeyPrefix:   "get_user_connections_followers",
		})),
		socialHandler.GetUserConnectionsFollowersHandler,
	)

	connectionRoute.Get(
		"/:userID/user/following",
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 50,
			KeyPrefix:   "get_user_connections_following",
		})),
		socialHandler.GetUserConnectionsFollowingHandler,
	)
}
