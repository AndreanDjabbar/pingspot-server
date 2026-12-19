package service

import (
	"context"
	"errors"

	userDTO "pingspot/internal/modules/user_service/dto"
	userModel "pingspot/internal/modules/user_service/model"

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

func (s *UserService) GetUserByID(ctx context.Context, userID uint) (*userDTO.UserDetails, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserDetailsDTO(user), nil
}

func (s *UserService) GetUsersByIDs(ctx context.Context, userIDs []uint) ([]userDTO.UserDetails, error) {
	users, err := s.userRepo.GetByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	userDetails := make([]userDTO.UserDetails, len(users))
	for i := range users {
		userDetails[i] = *toUserDetailsDTO(&users[i])
	}
	return userDetails, nil
}

func toUserDetailsDTO(user *userModel.User) *userDTO.UserDetails {
	return &userDTO.UserDetails{
		ID:         user.ID,
		Username:   user.Username,
		Email:      user.Email,
		FullName:   user.FullName,
		Provider:   string(user.Provider),
		IsVerified: user.IsVerified,
		ProviderID: user.ProviderID,
		Profile: userDTO.UserProfileDetails{
			ID:             user.Profile.ID,
			UserID:         user.Profile.UserID,
			Bio:            user.Profile.Bio,
			ProfilePicture: user.Profile.ProfilePicture,
			Gender:         user.Profile.Gender,
			Birthday:       user.Profile.Birthday,
		},
		IsDefaultUsername:          user.IsDefaultUsername,
		IsDisableEmailNotification: user.IsDisableEmailNotification,
		CreatedAt:                  user.CreatedAt,
		UpdatedAt:                  user.UpdatedAt,
	}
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
