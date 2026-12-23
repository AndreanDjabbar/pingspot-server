package bootstrap

import (
	authRouter "pingspot/internal/modules/auth_service/router"
	notificationRouter "pingspot/internal/modules/notification_service/router"
	reportRouter "pingspot/internal/modules/report_service/router"
	socialRouter "pingspot/internal/modules/social_service/router"
	userRouter "pingspot/internal/modules/user_service/router"

	"github.com/gofiber/fiber/v2"
)

func NewRoutes(app *fiber.App, deps *Dependencies) {
    api := app.Group("/pingspot/api")

    authRouter.Register(api, deps.AuthHandler)
    userRouter.Register(api, deps.UserHandler)
    socialRouter.Register(api, deps.SocialHandler, deps.IdempotencyRepo)
    reportRouter.Register(api, deps.ReportHandler, deps.IdempotencyRepo)
    notificationRouter.Register(api, deps.NotificationHandler)
}