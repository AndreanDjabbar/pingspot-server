package service

import (
	"context"
	userDTO "pingspot/internal/modules/user_service/dto"
)

type UserReader interface {
	IsEmailExist(ctx context.Context, email string) (bool, error)
	GetAuthUserByEmail(ctx context.Context, email string) (*userDTO.AuthUser, error)
	GetAuthUserByEmailOrUsername(ctx context.Context, emailOrUsername string) (*userDTO.AuthUser, error)
	GetAuthUserByID(ctx context.Context, userID uint) (*userDTO.AuthUser, error)
	GetAuthSessionByRefreshTokenID(ctx context.Context, refreshTokenID string) (*userDTO.AuthSession, error)
}
