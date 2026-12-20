package cron_worker

import (
	"context"
	reportDTO "pingspot/internal/modules/report_service/dto"
	userDTO "pingspot/internal/modules/user_service/dto"
)

type UserService interface {
	GetAuthUserByID(ctx context.Context, userID uint) (*userDTO.AuthUser, error)
}

type ReportService interface {
	GetReportsByStatus(ctx context.Context, status ...string) (*[]reportDTO.ReportMaintenance, error)
	GetSoftDeletedReports(ctx context.Context) ([]reportDTO.ReportMaintenance, error)
	ExpireReportIfInactive(ctx context.Context, reportID uint, lastUpdatedBefore int64) (bool, error)
	HardDeleteReportIfOlderThan(ctx context.Context, reportID uint, deletedBefore int64) (bool, error)
}