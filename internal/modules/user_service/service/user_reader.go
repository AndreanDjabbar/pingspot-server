package service

import (
	"context"
	"errors"

	userDTO "pingspot/internal/modules/user_service/dto"

	"gorm.io/gorm"
)

func (s *UserService) GetUserIdentityByID(ctx context.Context, userID uint) (*userDTO.UserIdentity, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &userDTO.UserIdentity{
		ID:       user.ID,
		Username: user.Username,
	}, nil
}

func (s *UserService) IsEmailExist(ctx context.Context, email string) (bool, error) {
	_, err := s.userRepo.GetAuthUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *UserService) GetAuthUserByEmail(ctx context.Context, email string) (*userDTO.AuthUser, error) {
	return s.userRepo.GetAuthUserByEmail(ctx, email)
}

func (s *UserService) GetAuthUserByEmailOrUsername(ctx context.Context, emailOrUsername string) (*userDTO.AuthUser, error) {
	return s.userRepo.GetAuthUserByEmailOrUsername(ctx, emailOrUsername)
}

func (s *UserService) GetAuthUserByID(ctx context.Context, userID uint) (*userDTO.AuthUser, error) {
	return s.userRepo.GetAuthUserByID(ctx, userID)
}

func (s *UserService) GetAuthSessionByRefreshTokenID(
	ctx context.Context,
	refreshTokenID string,
) (*userDTO.AuthSession, error) {
	return s.userSessionRepo.GetByRefreshTokenIDDTO(ctx, refreshTokenID)
}
