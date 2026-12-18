package router

import (
	
	"pingspot/internal/modules/report_service/handler"
	"pingspot/internal/infrastructure/database"
	"pingspot/internal/middleware"
	idempotentRepository "pingspot/internal/infrastructure/idempotency/repository"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Register(apiRoute fiber.Router, reportHandler *handler.ReportHandler) {
	postgreDB := database.GetPostgresDB()
	idempotencyRepo := idempotentRepository.NewIdempotencyRepository(postgreDB)

	reportRoute := apiRoute.Group("/report", middleware.ValidateAccessToken())

	reportRoute.Post("/",
		middleware.TimeoutMiddleware(20*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 8,
			KeyPrefix:   "create_report",
		})),
		middleware.IdempotencyMiddleware(idempotencyRepo),
		reportHandler.CreateReportHandler,
	)

	reportRoute.Put("/:reportID",
		middleware.TimeoutMiddleware(20*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      10 * time.Minute,
			MaxRequests: 15,
			KeyPrefix:   "edit_report",
		})),
		reportHandler.EditReportHandler,
	)

	reportRoute.Get("/",
		middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "get_reports",
		})),
		reportHandler.GetReportHandler,
	)

	reportRoute.Get("/search",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "report_search",
		})),
		reportHandler.GetReportSearch,
	)

	reportRoute.Post("/:reportID/reaction", middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 30,
			KeyPrefix:   "create_report_reaction",
		})),
		middleware.IdempotencyMiddleware(idempotencyRepo),
		reportHandler.ReactionReportHandler,
	)

	reportRoute.Post("/:reportID/vote",
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 30,
			KeyPrefix:   "create_report_vote",
		})),
		middleware.IdempotencyMiddleware(idempotencyRepo),
		reportHandler.VoteReportHandler,
	)

	reportRoute.Post("/:reportID/progress", middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 30,
			KeyPrefix:   "upload_progress_report",
		})),
		middleware.IdempotencyMiddleware(idempotencyRepo),
		reportHandler.UploadProgressReportHandler,
	)

	reportRoute.Get("/:reportID/progress", middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "get_progress_report",
		})),
		reportHandler.GetProgressReportHandler,
	)

	reportRoute.Delete("/:reportID",
		middleware.TimeoutMiddleware(10*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 30,
			KeyPrefix:   "delete_report",
		})),
		reportHandler.DeleteReportHandler,
	)

	reportRoute.Post("/:reportID/comment", middleware.TimeoutMiddleware(8*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 50,
			KeyPrefix:   "create_report_comment",
		})),
		middleware.IdempotencyMiddleware(idempotencyRepo),
		reportHandler.CreateReportCommentHandler,
	)

	reportRoute.Get("/:reportID/comment",
		middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "get_report_comments",
		})),
		reportHandler.GetReportCommentsHandler,
	)

	reportRoute.Get("/comment/replies/:commentID", middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "get_report_comment_replies",
		})),
		reportHandler.GetReportCommentRepliesHandler,
	)

	reportRoute.Get("/statistics",
		middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "report_statistics",
		})),
		reportHandler.GetReportStatisticsHandler,
	)

	reportRoute.Post(
		"/:reportID/save",
		middleware.TimeoutMiddleware(5*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 30,
			KeyPrefix:   "create_report_saved",
		})),
		reportHandler.SaveReportHandler,
	)

	reportRoute.Get(
		"/save",
		middleware.TimeoutMiddleware(15*time.Second),
		middleware.UserRateLimiterMiddleware(middleware.NewRateLimiter(middleware.RateLimiterConfig{
			Window:      1 * time.Minute,
			MaxRequests: 100,
			KeyPrefix:   "get_saved_reports",
		})),
		reportHandler.GetSavedReportsHandler,
	)
}
