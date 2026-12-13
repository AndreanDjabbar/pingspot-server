package dto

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
