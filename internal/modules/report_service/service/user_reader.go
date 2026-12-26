package service

import (
	"context"
	userDTO "pingspot/internal/modules/user_service/dto"
)

type UserReader interface {
	GetUserByID(ctx context.Context, userID uint) (*userDTO.UserDetails, error)
	GetUsersByIDs(ctx context.Context, userIDs []uint) ([]userDTO.UserDetails, error)
}
