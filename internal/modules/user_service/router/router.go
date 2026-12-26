package router

import (
	"pingspot/internal/middleware"
	"pingspot/internal/modules/user_service/handler"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Register(apiRoute fiber.Router, userHandler *handler.UserHandler) {
	userRoute := apiRoute.Group("/user", middleware.ValidateAccessToken())

	userRoute.Get("/statistics",
		middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "user_statistics",
		})),
		userHandler.GetUserStatistics,
	)

	userRoute.Patch(
		"/email-notification-preference",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 50,
			KeyPrefix:   "user_email_notification",
		})),
		userHandler.UpdateEmailNotificationPreference,
	)

	userRoute.Get("/search",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "user_search",
		})),
		userHandler.GetUserSearch,
	)
	profileRoute := apiRoute.Group("/user/profile", middleware.ValidateAccessToken())

	profileRoute.Get("/",
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 50,
			KeyPrefix:   "get_user_profile",
		})),
		userHandler.GetProfileHandler,
	)
	profileRoute.Get("/:username",
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "get_profile_by_username",
		})),
		userHandler.GetProfileByUsernameHandler,
	)
	profileRoute.Post("/",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "save_user_profile",
		})),
		userHandler.SaveUserProfileHandler,
	)

	securityRoute := apiRoute.Group("/user/security", middleware.ValidateAccessToken())

	securityRoute.Post("/",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 50,
			KeyPrefix:   "save_user_security",
		})),
		userHandler.SaveUserSecurityHandler,
	)
}
