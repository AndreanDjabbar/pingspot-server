package dto

import socialModel "pingspot/internal/modules/social_service/model"

type Follow struct {
	ID             uint                      `gorm:"primaryKey"`
	FollowingID    uint                      `gorm:"not null"`
	FollowingType  socialModel.FollowingType `gorm:"not null"`
	FollowerUserID uint                      `gorm:"not null"`
	CreatedAt      int64                     `gorm:"autoCreateTime"`
}

type UserConnection struct {
	UserID         uint    `json:"userID"`
	FollowID       uint    `json:"followID"`
	Username       string  `json:"username"`
	FullName       string  `json:"fullName"`
	ProfilePicture *string `json:"profilePicture"`
	Status         string  `json:"status"`
	Relation       string  `json:"relation"`
}

type GetConnectionsRepositoryResponse struct {
	UserID         uint                `json:"userID"`
	Username       string              `json:"username"`
	FullName       string              `json:"fullName"`
	ProfilePicture *string             `json:"profilePicture"`
	Follow         *socialModel.Follow `json:"follow"`
}
