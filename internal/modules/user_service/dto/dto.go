package dto

import "time"

type UserProfile struct {
	UserID         uint    `json:"userID"`
	FullName       string  `json:"fullName"`
	Bio            *string `json:"bio"`
	ProfilePicture *string `json:"profilePicture"`
	Username       string  `json:"username"`
	Gender         *string `json:"gender"`
	Birthday       *string `json:"birthday"`
}

type UserDetails struct {
	ID                         uint               `json:"id"`
	Username                   string             `json:"username"`
	Email                      string             `json:"email"`
	FullName                   string             `json:"fullName"`
	Provider                   string             `json:"provider"`
	IsVerified                 bool               `json:"isVerified"`
	ProviderID                 *string            `json:"providerId,omitempty"`
	Profile                    UserProfileDetails `json:"profile"`
	IsDefaultUsername          bool               `json:"isDefaultUsername"`
	IsDisableEmailNotification bool               `json:"isDisableEmailNotification"`
	CreatedAt                  time.Time          `json:"createdAt"`
	UpdatedAt                  time.Time          `json:"updatedAt"`
}

type UserIdentity struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

type UserProfileDetails struct {
	ID             uint    `json:"id"`
	UserID         uint    `json:"userId"`
	Bio            *string `json:"bio,omitempty"`
	ProfilePicture *string `json:"profilePicture,omitempty"`
	Gender         *string `json:"gender,omitempty"`
	Birthday       *string `json:"birthday,omitempty"`
}

type SearchUsers struct {
	UserID         uint    `json:"userID"`
	FullName       string  `json:"fullName"`
	Bio            *string `json:"bio"`
	ProfilePicture *string `json:"profilePicture"`
	Username       string  `json:"username"`
	Birthday       *string `json:"birthday"`
}

type AuthUser struct {
	ID                         uint    `json:"id"`
	Username                   string  `json:"username"`
	Email                      string  `json:"email"`
	Password                   *string `json:"-"`
	FullName                   string  `json:"fullName"`
	Provider                   string  `json:"provider"`
	IsVerified                 bool    `json:"isVerified"`
	ProviderID                 *string `json:"providerId,omitempty"`
	IsDisableEmailNotification bool    `json:"isDisableEmailNotification"`
}

type AuthSession struct {
	ID                 uint   `json:"id"`
	UserID             uint   `json:"userId"`
	RefreshTokenID     string `json:"refreshTokenId"`
	HashedRefreshToken string `json:"-"`
	IPAddress          string `json:"ipAddress"`
	UserAgent          string `json:"userAgent"`
	IsActive           bool   `json:"isActive"`
	ExpiresAt          int64  `json:"expiresAt"`
}
