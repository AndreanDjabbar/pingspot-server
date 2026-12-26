package service

import (
	"context"
	userDTO "pingspot/internal/modules/user_service/dto"
)

type UserCreator interface {
	CreateUserWithProfile(
		ctx context.Context,
		req userDTO.CreateUserRequest,
	) (*userDTO.CreateUserResponse, error)
	SaveAuthUser(ctx context.Context, user *userDTO.AuthUser) error
	UpdateAuthUserByEmail(ctx context.Context, email string, updatedUser *userDTO.AuthUser) (*userDTO.AuthUser, error)
	CreateAuthSession(ctx context.Context, session *userDTO.AuthSession) (*userDTO.AuthSession, error)
	UpdateAuthSession(ctx context.Context, session *userDTO.AuthSession) error
}
