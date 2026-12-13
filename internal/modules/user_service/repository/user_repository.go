package repository

import (
	"context"
	"fmt"
	userDTO "pingspot/internal/modules/user_service/dto"
	userModel "pingspot/internal/modules/user_service/model"
	"regexp"
	"strings"

	"gorm.io/gorm"
)

type UserRepository interface {
	WithTX(tx *gorm.DB) UserRepository
	UpdateByEmail(ctx context.Context, email string, updatedUser *userModel.User) (*userModel.User, error)
	GetByID(ctx context.Context, userID uint) (*userModel.User, error)
	GetByEmailOrUsername(ctx context.Context, emailOrUsername string) (*userModel.User, error)
	GetByIDs(ctx context.Context, userIDs []uint) ([]userModel.User, error)
	GetByEmail(ctx context.Context, email string) (*userModel.User, error)
	GetAuthUserByEmail(ctx context.Context, email string) (*userDTO.AuthUser, error)
	GetAuthUserByEmailOrUsername(ctx context.Context, emailOrUsername string) (*userDTO.AuthUser, error)
	GetAuthUserByID(ctx context.Context, userID uint) (*userDTO.AuthUser, error)
	CreateAuthUser(ctx context.Context, user *userDTO.AuthUser) (*userDTO.AuthUser, error)
	SaveAuthUser(ctx context.Context, user *userDTO.AuthUser) error
	UpdateAuthUserByEmail(ctx context.Context, email string, updatedUser *userDTO.AuthUser) (*userDTO.AuthUser, error)
	GetByUsername(ctx context.Context, username string) (*userModel.User, error)
	Save(ctx context.Context, user *userModel.User) error
	Create(ctx context.Context, user *userModel.User) (*userModel.User, error)
	Update(ctx context.Context, user *userModel.User) (*userModel.User, error)
	FullTextSearchUsers(ctx context.Context, query string, limit int) (*[]userModel.User, error)
	FullTextSearchUsersPaginated(ctx context.Context, searchQuery string, limit int, cursorID uint, verified bool) (*[]userModel.User, error)
	UpdateFullName(ctx context.Context, userID uint, fullName string) error
	Get(ctx context.Context) (*[]userModel.User, error)
	GetByUserGenderCount(ctx context.Context) (map[string]int64, error)
	GetMonthlyUserCounts(ctx context.Context) (map[string]int64, error)
	GetUsersCount(ctx context.Context) (int64, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) WithTX(tx *gorm.DB) UserRepository {
	return &userRepository{
		db: tx,
	}
}

func (r *userRepository) Get(ctx context.Context) (*[]userModel.User, error) {
	var users []userModel.User
	if err := r.db.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}
	return &users, nil
}

func (r *userRepository) GetUsersCount(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Preload("Profile").
		Model(&userModel.User{}).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *userRepository) Update(ctx context.Context, user *userModel.User) (*userModel.User, error) {
	if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) GetByUserGenderCount(ctx context.Context) (map[string]int64, error) {
	var results []struct {
		Gender string
		Count  int64
	}
	err := r.db.WithContext(ctx).
		Model(&userModel.UserProfile{}).
		Select("gender, COUNT(*) as count").
		Group("gender").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}
	genderCountMap := make(map[string]int64)
	for _, result := range results {
		genderCountMap[result.Gender] = result.Count
	}
	return genderCountMap, nil
}

func (r *userRepository) GetMonthlyUserCounts(ctx context.Context) (map[string]int64, error) {
	var results []struct {
		Month string
		Count int64
	}
	err := r.db.WithContext(ctx).
		Model(&userModel.User{}).
		Select("to_char(created_at, 'YYYY-MM') as month, COUNT(*) as count").
		Group("month").
		Order("month").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}
	monthlyCountMap := make(map[string]int64)
	for _, result := range results {
		monthlyCountMap[result.Month] = result.Count
	}
	return monthlyCountMap, nil
}

func (r *userRepository) FullTextSearchUsers(ctx context.Context, searchQuery string, limit int) (*[]userModel.User, error) {
	var users []userModel.User

	if strings.TrimSpace(searchQuery) == "" {
		return &users, nil
	}

	searchQuery = strings.ToLower(searchQuery)
	searchQuery = regexp.MustCompile(`[^a-z0-9\s]`).ReplaceAllString(searchQuery, "")
	searchQuery = strings.TrimSpace(searchQuery)
	searchQuery = regexp.MustCompile(`\s+`).ReplaceAllString(searchQuery, " & ")
	searchQuery += ":*"

	err := r.db.WithContext(ctx).
		Preload("Profile").
		Where("search_vector @@ to_tsquery('simple', ?)", searchQuery).
		Order(gorm.Expr("ts_rank(search_vector, to_tsquery('simple', ?)) DESC", searchQuery)).
		Limit(limit).
		Find(&users).Error

	return &users, err
}

func (r *userRepository) FullTextSearchUsersPaginated(ctx context.Context, searchQuery string, limit int, cursorID uint, verified bool) (*[]userModel.User, error) {
	var users []userModel.User

	searchQuery = strings.TrimSpace(searchQuery)

	if searchQuery == "" {
		if err := r.db.WithContext(ctx).
			Preload("Profile").
			Where("id > ? AND is_verified = ?", cursorID, verified).
			Order("id ASC").
			Limit(limit).
			Find(&users).Error; err != nil {
			return nil, err
		}
		return &users, nil
	}

	searchQuery = strings.ToLower(searchQuery)
	searchQuery = regexp.MustCompile(`[^a-z0-9\s]`).ReplaceAllString(searchQuery, "")
	searchQuery = strings.TrimSpace(searchQuery)
	searchQuery = regexp.MustCompile(`\s+`).ReplaceAllString(searchQuery, " & ")
	searchQuery += ":*"

	tx := r.db.WithContext(ctx).
		Preload("Profile").
		Where("search_vector @@ to_tsquery('simple', ?)", searchQuery).
		Where("is_verified = ?", verified)

	if cursorID != 0 {
		tx = tx.Where(`id > ?`, cursorID)
	}

	err := tx.
		Order(fmt.Sprintf("ts_rank(search_vector, to_tsquery('simple', '%s')) DESC", searchQuery)).
		Order("id ASC").
		Limit(limit).
		Find(&users).Error

	return &users, err
}

func (r *userRepository) GetByIDs(ctx context.Context, userIDs []uint) ([]userModel.User, error) {
	var users []userModel.User
	if err := r.db.WithContext(ctx).
		Preload("Profile").
		Where("id IN ?", userIDs).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) GetAuthUserByEmail(ctx context.Context, email string) (*userDTO.AuthUser, error) {
	user, err := r.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return toAuthUserDTO(user), nil
}

func (r *userRepository) GetAuthUserByEmailOrUsername(ctx context.Context, emailOrUsername string) (*userDTO.AuthUser, error) {
	user, err := r.GetByEmailOrUsername(ctx, emailOrUsername)
	if err != nil {
		return nil, err
	}
	return toAuthUserDTO(user), nil
}

func (r *userRepository) GetAuthUserByID(ctx context.Context, userID uint) (*userDTO.AuthUser, error) {
	user, err := r.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toAuthUserDTO(user), nil
}

func (r *userRepository) CreateAuthUser(ctx context.Context, user *userDTO.AuthUser) (*userDTO.AuthUser, error) {
	created, err := r.Create(ctx, &userModel.User{
		Username:                   user.Username,
		Email:                      user.Email,
		Password:                   user.Password,
		FullName:                   user.FullName,
		Provider:                   userModel.Provider(user.Provider),
		IsVerified:                 user.IsVerified,
		ProviderID:                 user.ProviderID,
		IsDisableEmailNotification: user.IsDisableEmailNotification,
	})
	if err != nil {
		return nil, err
	}
	return toAuthUserDTO(created), nil
}

func (r *userRepository) SaveAuthUser(ctx context.Context, user *userDTO.AuthUser) error {
	current, err := r.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}
	current.IsVerified = user.IsVerified
	return r.Save(ctx, current)
}

func (r *userRepository) UpdateAuthUserByEmail(ctx context.Context, email string, user *userDTO.AuthUser) (*userDTO.AuthUser, error) {
	updated, err := r.UpdateByEmail(ctx, email, &userModel.User{
		Username:                   user.Username,
		Email:                      user.Email,
		Password:                   user.Password,
		FullName:                   user.FullName,
		Provider:                   userModel.Provider(user.Provider),
		IsVerified:                 user.IsVerified,
		ProviderID:                 user.ProviderID,
		IsDisableEmailNotification: user.IsDisableEmailNotification,
	})
	if err != nil {
		return nil, err
	}
	return toAuthUserDTO(updated), nil
}

func toAuthUserDTO(user *userModel.User) *userDTO.AuthUser {
	return &userDTO.AuthUser{
		ID:                         user.ID,
		Username:                   user.Username,
		Email:                      user.Email,
		Password:                   user.Password,
		FullName:                   user.FullName,
		Provider:                   string(user.Provider),
		IsVerified:                 user.IsVerified,
		ProviderID:                 user.ProviderID,
		IsDisableEmailNotification: user.IsDisableEmailNotification,
	}
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*userModel.User, error) {
	var user userModel.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByEmailOrUsername(ctx context.Context, emailOrUsername string) (*userModel.User, error) {
	var user userModel.User
	if err := r.db.WithContext(ctx).Where("email = ? OR username = ?", emailOrUsername, emailOrUsername).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*userModel.User, error) {
	var user userModel.User
	if err := r.db.WithContext(ctx).Preload("Profile").Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) UpdateByEmail(ctx context.Context, email string, updatedUser *userModel.User) (*userModel.User, error) {
	var user userModel.User
	if err := r.db.WithContext(ctx).Model(&user).Where("email = ?", email).Updates(updatedUser).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByID(ctx context.Context, userID uint) (*userModel.User, error) {
	var user userModel.User
	if err := r.db.WithContext(ctx).Preload("Profile").First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *userModel.User) (*userModel.User, error) {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) Save(ctx context.Context, user *userModel.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *userRepository) UpdateFullName(ctx context.Context, userID uint, fullName string) error {
	return r.db.WithContext(ctx).Model(&userModel.User{}).
		Where("id = ?", userID).
		Update("full_name", fullName).Error
}
