package service

import "context"

type SocialReader interface {
	GetFollowersIDsByUserID(ctx context.Context, userID uint) ([]uint, error)
}