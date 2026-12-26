package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"pingspot/internal/bootstrap"
	"pingspot/internal/config"
	"pingspot/internal/infrastructure/database"
	outboxRepository "pingspot/internal/infrastructure/outbox/repository"
	outbox "pingspot/internal/infrastructure/outbox/service"
	"pingspot/internal/infrastructure/redis"
	"pingspot/internal/logger"
	"pingspot/internal/server"
	"pingspot/internal/task"
	"pingspot/internal/util"
	asynqWorker "pingspot/internal/worker/asynq_worker"
	cronWorker "pingspot/internal/worker/cron_worker"
	"pingspot/migration"
	"strconv"
	"syscall"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

func main() {
	if err := config.LoadEnvConfig(); err != nil {
		panic(fmt.Sprintf("failed to load env config: %v", err))
	}

	err := logger.InitLogger("")
	defer logger.Logger.Sync()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize logger: %v", err))
	}

	postgresConfig := config.LoadPostgresConfig()
	if err := database.InitPostgres(postgresConfig); err != nil {
		logger.Error("Failed to initialize PostgreSQL", zap.Error(err))
		panic(fmt.Sprintf("failed to initialize PostgreSQL: %v", err))
	}

	mongoConfig := config.LoadMongoDBConfig()
	if err := database.InitMongoDB(mongoConfig); err != nil {
		logger.Error("Failed to initialize MongoDB", zap.Error(err))
		panic(fmt.Sprintf("failed to initialize MongoDB: %v", err))
	}

	redisConfig := config.LoadRedisConfig()
	if err := redis.InitRedis(redisConfig); err != nil {
		logger.Error(
			"Redis is unavailable. Redis-dependent features may be temporarily unavailable",
			zap.Error(err),
		)
	}

	if err := config.InitGoogleAuth(); err != nil {
		logger.Error("Failed to initialize Google Auth", zap.Error(err))
		panic(fmt.Sprintf("failed to initialize Google Auth: %v", err))
	}

	db := database.GetPostgresDB()
	if err := migration.Migrate(db); err != nil {
		logger.Error("Failed to run migrations", zap.Error(err))
		panic(fmt.Sprintf("failed to run migrations: %v", err))
	}

	if _, err := os.Stat("uploads"); os.IsNotExist(err) {
		if err := os.MkdirAll("uploads/user", os.ModePerm); err != nil {
			logger.Error("Failed to create uploads/user directory", zap.Error(err))
		}

		if err := os.MkdirAll("uploads/main/report", os.ModePerm); err != nil {
			logger.Error("Failed to create uploads/main directory", zap.Error(err))
		}

		if err := os.MkdirAll("uploads/main/report/progress", os.ModePerm); err != nil {
			logger.Error("Failed to create uploads/main/report/progress directory", zap.Error(err))
		}

		if err := os.MkdirAll("uploads/main/report/comments", os.ModePerm); err != nil {
			logger.Error("Failed to create uploads/main/report/comments directory", zap.Error(err))
		}
	}

	outboxRepo := outboxRepository.NewOutboxRepository(db)
	redisAddress := fmt.Sprintf("%s:%s", util.RedisHost(), util.RedisPort())
	redisClient := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddress})
	defer redisClient.Close()

	tasksService := task.NewTaskService(redisClient)

	outboxService := outbox.NewOutboxService(outboxRepo, tasksService)
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go outboxService.Run(ctx)

	workerServer := asynqWorker.NewWorkerServer(redisConfig)

	workerClient := workerServer.GetClient()
	defer workerClient.Close()

	postgreDB := database.GetPostgresDB()
	redisInfra := redis.GetRedis()
	mongoDB := database.GetMongoDB()

	transactionManager := database.NewTransactionManager(postgreDB)

	dependencies := bootstrap.NewDependencies(
		postgreDB,
		&redisInfra,
		transactionManager,
		mongoDB,
		workerClient,
	)

	go func() {
		logger.Info("Starting cron jobs")
		cronWorker.StartCron(dependencies.CronHandler)
	}()

	registerHandlers := func(mux *asynq.ServeMux) {
		bootstrap.RegisterWorkerHandlers(mux, dependencies)
	}

	go func() {
		logger.Info("Starting Asynq worker server")

		if err := workerServer.Run(registerHandlers); err != nil {
			logger.Error("Asynq worker server error", zap.Error(err))
		}
	}()

	server := server.New(*dependencies)

	port, _ := strconv.Atoi(util.Port())
	host := util.Host()
	logger.Info("Starting server on port", zap.Int("port", port), zap.String("host", host))
	err = server.Listen(fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		logger.Error("Failed to start server", zap.Error(err))
		panic(fmt.Sprintf("http server error: %s", err))
	}

	logger.Info("Server stopped.")
}
