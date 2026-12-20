package asynq_worker

import (
	"context"
	userDTO "pingspot/internal/modules/user_service/dto"
)

type UserService interface {
	GetUsersByIDs(ctx context.Context, userIDs []uint) ([]userDTO.UserDetails, error)
	GetUserByID(ctx context.Context, userID uint) (*userDTO.UserDetails, error)
}

type ReportService interface {
	AutoResolveReport(ctx context.Context, reportID uint) error
}

type SocialService interface {
	GetFollowersIDsByUserID(ctx context.Context, userID uint) ([]uint, error)
}