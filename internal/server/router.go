package server

import (
	authRouter "pingspot/internal/modules/auth_service/router"
	mainRouter "pingspot/internal/modules/report_service/router"
	userRouter "pingspot/internal/modules/user_service/router"
	socialRouter "pingspot/internal/modules/social_service/router"
	notificationRouter "pingspot/internal/modules/notification_service/router"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App) {
	userRouter.RegisterUserRoutes(app)
	authRouter.RegisterAuthRoutes(app)
	mainRouter.RegisterReportRoutes(app)
	socialRouter.RegisterSocialRoutes(app)
	notificationRouter.RegisterNotificationRoutes(app)
}
