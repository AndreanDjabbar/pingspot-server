package router

import (
	"pingspot/internal/infrastructure/database"
	idempotentRepository "pingspot/internal/infrastructure/idempotency/repository"
	"pingspot/internal/middleware"
	"pingspot/internal/modules/social_service/handler"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Register(apiRoute fiber.Router, socialHandler *handler.SocialHandler) {
	db := database.GetPostgresDB()
	idempotencyRepo := idempotentRepository.NewIdempotencyRepository(db)

	followRoute := apiRoute.Group("/social/follow", middleware.ValidateAccessToken())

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

	connectionRoute := apiRoute.Group("/social/connection", middleware.ValidateAccessToken())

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
