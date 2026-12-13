package repository

import (
	"context"
	userModel "pingspot/internal/modules/user_service/model"

	"gorm.io/gorm"
)

type UserProfileRepository interface {
	WithTX(tx *gorm.DB) UserProfileRepository
	CreateForUser(ctx context.Context, userID uint) error
	SaveByID(ctx context.Context, userID uint, profile *userModel.UserProfile) (*userModel.UserProfile, error)
	GetByID(ctx context.Context, userID uint) (*userModel.UserProfile, error)
	Create(ctx context.Context, profile *userModel.UserProfile) (*userModel.UserProfile, error)
	Update(ctx context.Context, profile *userModel.UserProfile) (*userModel.UserProfile, error)
}

type userProfileRepository struct {
	db *gorm.DB
}

func NewUserProfileRepository(db *gorm.DB) UserProfileRepository {
	return &userProfileRepository{db: db}
}

func (r *userProfileRepository) WithTX(tx *gorm.DB) UserProfileRepository {
	return &userProfileRepository{
		db: tx,
	}
}

func (r *userProfileRepository) SaveByID(ctx context.Context, userID uint, profile *userModel.UserProfile) (*userModel.UserProfile, error) {
	if err := r.db.WithContext(ctx).Save(profile).Error; err != nil {
		return nil, err
	}
	return profile, nil
}

func (r *userProfileRepository) GetByID(ctx context.Context, userID uint) (*userModel.UserProfile, error) {
	var profile userModel.UserProfile
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *userProfileRepository) Create(ctx context.Context, profile *userModel.UserProfile) (*userModel.UserProfile, error) {
	if err := r.db.WithContext(ctx).Create(profile).Error; err != nil {
		return nil, err
	}
	return profile, nil
}

func (r *userProfileRepository) CreateForUser(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Create(&userModel.UserProfile{UserID: userID}).Error
}

func (r *userProfileRepository) Update(ctx context.Context, profile *userModel.UserProfile) (*userModel.UserProfile, error) {
	if err := r.db.WithContext(ctx).Save(profile).Error; err != nil {
		return nil, err
	}
	return profile, nil
}
