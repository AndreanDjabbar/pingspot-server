package server

import (
	"fmt"
	"pingspot/internal/bootstrap"
	"pingspot/internal/infrastructure/database"
	"pingspot/internal/infrastructure/redis"
	"pingspot/internal/logger"
	"pingspot/internal/middleware"
	"pingspot/internal/util"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/hibiken/asynq"
)

type FiberServer struct {
	*fiber.App
}

func New() *FiberServer {
	app := fiber.New(fiber.Config{
		ServerHeader: "Pingspot Server",
		AppName:      "Pingspot API Server",
		BodyLimit:    10 * 1024 * 1024,
	})

	app.Static("/user", "./uploads/user")
	app.Static("/main", "./uploads/main")

	app.Use(cors.New(cors.Config{
		AllowOrigins:     util.AllowedOrigins(),
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Accept,Authorization,Content-Type,X-Requested-With,Idempotency-Key",
		ExposeHeaders:    "Set-Cookie",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	app.Use(middleware.RequestIDMiddleware())
	app.Use(middleware.LoggingMiddleware())
	app.Use(middleware.GlobalRateLimiterMiddleware())

	postgreDB := database.GetPostgresDB()
	redisClient := redis.GetRedis()
	mongoDB := database.GetMongoDB()
	transactionManager := database.NewTransactionManager(database.GetPostgresDB())
	redisAddress := fmt.Sprintf("%s:%s", util.RedisHost(), util.RedisPort())
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddress})

	dependencies := bootstrap.NewDependencies(
		postgreDB,
		&redisClient,
		transactionManager,
		mongoDB,
		client,
	)
	bootstrap.NewRoutes(app, dependencies)

	return &FiberServer{
		App: app,
	}
}

func DefaultHandler(c *fiber.Ctx) error {
	logger.Info("DEFAULT CONTROLLER")
	data := map[string]any{
		"message":    "Welcome to Pingspot API.. Please check the repository for more information.",
		"repository": util.GithubRepoURL(),
	}
	return util.ResponseSuccess(c, 200, "Welcome to Pingspot API", "data", data)
}