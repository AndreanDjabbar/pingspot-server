package service

import (
	"context"
	userDTO "pingspot/internal/modules/user_service/dto"
)

type UserReader interface {
	GetUserIdentityByID(ctx context.Context, userID uint) (*userDTO.UserIdentity, error)
}
