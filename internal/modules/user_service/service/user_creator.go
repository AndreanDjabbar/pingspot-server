package service

import (
	"context"
	userDTO "pingspot/internal/modules/user_service/dto"
	userModel "pingspot/internal/modules/user_service/model"

	"gorm.io/gorm"
)

func (s *UserService) CreateUserWithProfile(
	ctx context.Context,
	req userDTO.CreateUserRequest,
) (*userDTO.CreateUserResponse, error) {

	var response *userDTO.CreateUserResponse

	err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		txUserRepo := s.userRepo.WithTX(tx)
		txProfileRepo := s.userProfileRepo.WithTX(tx)

		user := userModel.User{
			Username:                   req.Username,
			Email:                      req.Email,
			Password:                   req.Password,
			FullName:                   req.FullName,
			Provider:                   userModel.Provider(req.Provider),
			IsVerified:                 req.IsVerified,
			ProviderID:                 req.ProviderID,
			IsDisableEmailNotification: req.IsDisableEmailNotification,
		}

		createdUser, err := txUserRepo.Create(ctx, &user)
		if err != nil {
			return err
		}

		if err := txProfileRepo.CreateForUser(ctx, createdUser.ID); err != nil {
			return err
		}

		response = &userDTO.CreateUserResponse{
			ID:                         createdUser.ID,
			Username:                   createdUser.Username,
			Email:                      createdUser.Email,
			FullName:                   createdUser.FullName,
			Provider:                   string(createdUser.Provider),
			IsVerified:                 createdUser.IsVerified,
			ProviderID:                 createdUser.ProviderID,
			IsDisableEmailNotification: createdUser.IsDisableEmailNotification,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return response, nil
}

func (s *UserService) SaveAuthUser(ctx context.Context, user *userDTO.AuthUser) error {
	return s.userRepo.SaveAuthUser(ctx, user)
}

func (s *UserService) UpdateAuthUserByEmail(
	ctx context.Context,
	email string,
	updatedUser *userDTO.AuthUser,
) (*userDTO.AuthUser, error) {
	return s.userRepo.UpdateAuthUserByEmail(ctx, email, updatedUser)
}

func (s *UserService) CreateAuthSession(
	ctx context.Context,
	session *userDTO.AuthSession,
) (*userDTO.AuthSession, error) {
	var createdSession *userDTO.AuthSession
	err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		var err error
		createdSession, err = s.userSessionRepo.WithTX(tx).CreateDTO(ctx, session)
		return err
	})
	if err != nil {
		return nil, err
	}
	return createdSession, nil
}

func (s *UserService) UpdateAuthSession(ctx context.Context, session *userDTO.AuthSession) error {
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		return s.userSessionRepo.WithTX(tx).UpdateDTO(ctx, session)
	})
}
