package repository

import (
	"context"
	authDTO "pingspot/internal/modules/auth_service/dto"
	userModel "pingspot/internal/modules/user_service/model"

	"gorm.io/gorm"
)

type UserSessionRepository interface {
	WithTX(tx *gorm.DB) UserSessionRepository
	Create(ctx context.Context, user *userModel.UserSession) (*userModel.UserSession, error)
	GetByID(ctx context.Context, id uint) (*userModel.UserSession, error)
	GetByRefreshTokenID(ctx context.Context, refreshTokenID string) (*userModel.UserSession, error)
	Update(ctx context.Context, userSession *userModel.UserSession) error
	CreateDTO(ctx context.Context, session *authDTO.AuthSession) (*authDTO.AuthSession, error)
	GetByRefreshTokenIDDTO(ctx context.Context, refreshTokenID string) (*authDTO.AuthSession, error)
	UpdateDTO(ctx context.Context, session *authDTO.AuthSession) error
}

type userSessionRepository struct {
	db *gorm.DB
}

func NewUserSessionRepository(db *gorm.DB) UserSessionRepository {
	return &userSessionRepository{db: db}
}

func (r *userSessionRepository) WithTX(tx *gorm.DB) UserSessionRepository {
	return &userSessionRepository{
		db: tx,
	}
}

func (r *userSessionRepository) Create(ctx context.Context, userSession *userModel.UserSession) (*userModel.UserSession, error) {
	if err := r.db.WithContext(ctx).Create(userSession).Error; err != nil {
		return nil, err
	}
	return userSession, nil
}

func (r *userSessionRepository) GetByID(ctx context.Context, id uint) (*userModel.UserSession, error) {
	var userSession userModel.UserSession
	if err := r.db.WithContext(ctx).First(&userSession, id).Error; err != nil {
		return nil, err
	}
	return &userSession, nil
}

func (r *userSessionRepository) Update(ctx context.Context, userSession *userModel.UserSession) error {
	if err := r.db.WithContext(ctx).Save(userSession).Error; err != nil {
		return err
	}
	return nil
}

func (r *userSessionRepository) GetByRefreshTokenID(ctx context.Context, refreshTokenID string) (*userModel.UserSession, error) {
	var userSession userModel.UserSession
	if err := r.db.WithContext(ctx).Where("refresh_token_id = ?", refreshTokenID).First(&userSession).Error; err != nil {
		return nil, err
	}
	return &userSession, nil
}

func (r *userSessionRepository) CreateDTO(ctx context.Context, session *authDTO.AuthSession) (*authDTO.AuthSession, error) {
	created, err := r.Create(ctx, &userModel.UserSession{
		UserID:             session.UserID,
		RefreshTokenID:     session.RefreshTokenID,
		HashedRefreshToken: session.HashedRefreshToken,
		IPAddress:          session.IPAddress,
		UserAgent:          session.UserAgent,
		IsActive:           session.IsActive,
		ExpiresAt:          session.ExpiresAt,
	})
	if err != nil {
		return nil, err
	}
	return toUserSessionDTO(created), nil
}

func (r *userSessionRepository) GetByRefreshTokenIDDTO(ctx context.Context, refreshTokenID string) (*authDTO.AuthSession, error) {
	session, err := r.GetByRefreshTokenID(ctx, refreshTokenID)
	if err != nil {
		return nil, err
	}
	return toUserSessionDTO(session), nil
}

func (r *userSessionRepository) UpdateDTO(ctx context.Context, session *authDTO.AuthSession) error {
	return r.Update(ctx, &userModel.UserSession{
		ID:                 session.ID,
		UserID:             session.UserID,
		RefreshTokenID:     session.RefreshTokenID,
		HashedRefreshToken: session.HashedRefreshToken,
		IPAddress:          session.IPAddress,
		UserAgent:          session.UserAgent,
		IsActive:           session.IsActive,
		ExpiresAt:          session.ExpiresAt,
	})
}

func toUserSessionDTO(session *userModel.UserSession) *authDTO.AuthSession {
	return &authDTO.AuthSession{
		ID:                 session.ID,
		UserID:             session.UserID,
		RefreshTokenID:     session.RefreshTokenID,
		HashedRefreshToken: session.HashedRefreshToken,
		IPAddress:          session.IPAddress,
		UserAgent:          session.UserAgent,
		IsActive:           session.IsActive,
		ExpiresAt:          session.ExpiresAt,
	}
}
