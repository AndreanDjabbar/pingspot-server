package service

import "context"

func (s *SocialService) GetFollowersIDsByUserID(ctx context.Context, userID uint) ([]uint, error) {
	return s.followRepo.GetFollowersByUserID(ctx, userID)
}
