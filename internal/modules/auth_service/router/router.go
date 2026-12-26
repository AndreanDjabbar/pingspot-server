package router

import (
	"pingspot/internal/middleware"
	"pingspot/internal/modules/auth_service/handler"
	"time"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
)

func Register(apiRoute fiber.Router, authHandler *handler.AuthHandler) {

	authRoute := apiRoute.Group("/auth")

	authRoute.Post("/verification",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 6,
			KeyPrefix:   "email_verification",
		})),
		authHandler.VerificationHandler,
	)

	authRoute.Post("/register",
		middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 6,
			KeyPrefix:   "register",
		})),
		authHandler.RegisterHandler,
	)

	authRoute.Post("/login",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 6,
			KeyPrefix:   "login",
		})),
		authHandler.LoginHandler,
	)

	authRoute.Post("/logout",
		middleware.ValidateAccessToken(),
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 5,
			KeyPrefix:   "logout",
		})),
		authHandler.LogoutHandler,
	)

	authRoute.Post("/forgot-password/email-verification",
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 6,
			KeyPrefix:   "forgot_password_email_verification",
		})),
		middleware.TimeoutMiddleware(10*time.Second),
		authHandler.ForgotPasswordEmailVerificationHandler,
	)

	authRoute.Post("/forgot-password/link-verification",
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 6,
			KeyPrefix:   "forgot_password_link_verification",
		})),
		authHandler.ForgotPasswordLinkVerificationHandler,
	)

	authRoute.Post("/forgot-password/reset-password",
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 6,
			KeyPrefix:   "forgot_password_reset_password",
		})),
		authHandler.ForgotPasswordResetPasswordHandler,
	)

	authRoute.Post("/refresh-token",
		middleware.TimeoutMiddleware(8*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 20,
			KeyPrefix:   "refresh_token",
		})),
		authHandler.RefreshTokenHandler,
	)

	authRoute.Get("/google",
		middleware.TimeoutMiddleware(3*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 10,
			KeyPrefix:   "google_auth",
		})),
		adaptor.HTTPHandlerFunc(authHandler.GoogleLoginHandler),
	)

	authRoute.Get("/google/callback",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 10,
			KeyPrefix:   "google_callback",
		})),
		adaptor.HTTPHandlerFunc(authHandler.GoogleCallbackHandler),
	)
}
