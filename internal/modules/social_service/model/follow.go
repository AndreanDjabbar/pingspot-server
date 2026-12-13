package model

type FollowingType string

const (
	FollowingTypeUser FollowingType = "user"
	FollowingTypeCommunity FollowingType = "community"
)

type Follow struct {
    ID             uint          `json:"id" gorm:"primaryKey"`
    FollowingID    uint          `json:"followingId" gorm:"not null;uniqueIndex:idx_unique_follow"`
    FollowingType  FollowingType `json:"followingType" gorm:"not null;uniqueIndex:idx_unique_follow"`
    FollowerUserID uint          `json:"followerUserId" gorm:"not null;uniqueIndex:idx_unique_follow"`
    CreatedAt      int64         `json:"createdAt" gorm:"autoCreateTime"`
}
