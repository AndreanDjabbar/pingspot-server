package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"pingspot/internal/domain/social_service/dto"
	socialRepository "pingspot/internal/domain/social_service/repository"
	userRepository "pingspot/internal/domain/user_service/repository"
	"pingspot/internal/infrastructure/database"
	"pingspot/internal/model"
	"pingspot/internal/repository"
	"pingspot/internal/task"
	"pingspot/internal/util"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type SocialService struct {
	followRepo   socialRepository.FollowRepository
	userRepo     userRepository.UserRepository
	txManager    database.TransactionManager
	tasksService task.TaskService
	outboxRepo	repository.OutboxRepository
}

func NewSocialService(txManager database.TransactionManager, followRepo socialRepository.FollowRepository, userRepo userRepository.UserRepository, tasksService task.TaskService, outboxRepo repository.OutboxRepository) *SocialService {
	return &SocialService{
		txManager:    txManager,
		followRepo:   followRepo,
		userRepo:     userRepo,
		tasksService: tasksService,
		outboxRepo:   outboxRepo,
	}
}

func (s *SocialService) Follow(
    ctx context.Context,
    userID uint,
    req dto.FollowRequest,
) (*dto.FollowResponse, error) {
    currentUser, err := s.userRepo.GetByID(ctx, userID)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, util.New(404, "USER_NOT_FOUND", "User not found", "", nil)
        }
        return nil, util.New(500, "USER_FETCH_FAILED", "Failed to retrieve user data", err.Error(), nil)
    }

    if currentUser.ID == req.FollowingID &&
        req.FollowingType == string(model.FollowingTypeUser) {
        return nil, util.New(400, "FOLLOW_SELF_NOT_ALLOWED", "Cannot follow yourself", "", nil)
    }

    var followProcess string

    follow := model.Follow{
        FollowingID:    req.FollowingID,
        FollowingType:  model.FollowingType(req.FollowingType),
        FollowerUserID: currentUser.ID,
    }

    existingFollow, err := s.followRepo.GetByFollowerAndFollowing(
        ctx, currentUser.ID, req.FollowingID, follow.FollowingType,
    )
    if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, util.New(500, "FOLLOW_CHECK_FAILED", "Failed to check follow status", err.Error(), nil)
    }

    err = s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
        txFollowRepo := s.followRepo.WithTX(tx)
        txOutboxRepo := s.outboxRepo.WithTX(tx)

        if existingFollow != nil {
            if err := txFollowRepo.Delete(ctx, existingFollow); err != nil {
                return util.New(500, "UNFOLLOW_FAILED", "Failed to unfollow user", err.Error(), nil)
            }

            followProcess = "unfollow"
            return nil
        }

        if err := txFollowRepo.Create(ctx, &follow); err != nil {
            if errors.Is(err, gorm.ErrDuplicatedKey) {
                return util.New(409, "ALREADY_FOLLOWING", "You are already following this user", "", nil)
            }
            return util.New(500, "FOLLOW_FAILED", "Failed to follow user", err.Error(), nil)
        }

        if follow.FollowingType == model.FollowingTypeUser {
            payload, err := json.Marshal(task.CreateNotificationPayload{
                UserID:      req.FollowingID,
                Title:       "Someone started following you",
                Description: fmt.Sprintf("User %s started following you", currentUser.Username),
                EntityID:    util.StrPtrOrNil(strconv.FormatUint(uint64(currentUser.ID), 10)),
                EntityType:  model.EntityTypeUser,
                Category:    model.UserNotificationCategory,
                Type:        model.NotificationTypeInfo,
            })
            if err != nil {
                return fmt.Errorf("marshal notification payload: %w", err)
            }

            event := model.OutboxEvent{
                EventType:   task.TaskCreateNotification,
                Payload:     payload,
                Status:      model.OutboxStatusPending,
                AvailableAt: time.Now(),
            }

            if err := txOutboxRepo.Create(ctx, &event); err != nil {
                return fmt.Errorf("create outbox event: %w", err)
            }
        }

        followProcess = "follow"
        return nil
    })

    if err != nil {
        return nil, err
    }

    return &dto.FollowResponse{
        FollowingID:    follow.FollowingID,
        FollowingType:  string(follow.FollowingType),
        FollowerUserID: follow.FollowerUserID,
        FollowProcess:  followProcess,
    }, nil
}

func (s *SocialService) GetFollowing(ctx context.Context, followingID uint, followingType string, currentUserID uint) (*dto.GetFollowDataResponse, error) {
	followingTypeEnum := model.FollowingType(followingType)
	followersCount, err := s.followRepo.GetFollowersCount(ctx, followingID, followingTypeEnum)
	if err != nil {
		return nil, util.New(500, "FOLLOWERS_COUNT_FETCH_FAILED", "Failed to retrieve follower count", err.Error(), nil)
	}
	followingCount, err := s.followRepo.GetFollowingCount(ctx, followingID, followingTypeEnum)
	if err != nil {
		return nil, util.New(500, "FOLLOWING_COUNT_FETCH_FAILED", "Failed to retrieve following count", err.Error(), nil)
	}
	myFollowData, err := s.followRepo.GetByFollowerAndFollowing(ctx, currentUserID, followingID, followingTypeEnum)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, util.New(500, "MY_FOLLOW_DATA_FETCH_FAILED", "Failed to retrieve my follow data", err.Error(), nil)
	}
	var myFollowDataDTO *dto.Follow
	if myFollowData != nil {
		myFollowDataDTO = &dto.Follow{
			ID:             myFollowData.ID,
			FollowingID:    myFollowData.FollowingID,
			FollowingType:  myFollowData.FollowingType,
			FollowerUserID: myFollowData.FollowerUserID,
			CreatedAt:      myFollowData.CreatedAt,
		}
	}
	return &dto.GetFollowDataResponse{
		FollowingID:    followingID,
		FollowersCount: followersCount,
		FollowingCount: followingCount,
		MyFollowData:   myFollowDataDTO,
	}, nil
}

func (s *SocialService) GetUserConnectionsFollowers(ctx context.Context, userID uint, cursorID *string) (*dto.GetUserConnectionsFollowersResponse, error) {
	const limit = 10

	userData, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, util.New(404, "USER_NOT_FOUND", "User not found", "", nil)
		}
		return nil, util.New(500, "USER_FETCH_FAILED", "Failed to retrieve user data", err.Error(), nil)
	}

	userFollowers, err := s.followRepo.GetFollowersByUserIDPaginated(ctx, userData.ID, limit, cursorID)
	if err != nil {
		return nil, util.New(500, "USER_CONNECTIONS_FETCH_FAILED", "Failed to retrieve user connections", err.Error(), nil)
	}

	var followersDTO []*dto.UserConnection
	for _, itemFollower := range userFollowers {
		followersDTO = append(followersDTO, &dto.UserConnection{
			UserID:         itemFollower.User.ID,
			Username:       itemFollower.User.Username,
			FullName:       itemFollower.User.FullName,
			ProfilePicture: itemFollower.User.Profile.ProfilePicture,
			Status:         "offline",
			Relation:       "follower",
			FollowID:       itemFollower.Follow.ID,
		})
	}
	return &dto.GetUserConnectionsFollowersResponse{
		Followers: followersDTO,
	}, nil
}

func (s *SocialService) GetUserConnectionsFollowing(ctx context.Context, userID uint, cursorID *string) (*dto.GetUserConnectionsFollowingResponse, error) {
	const limit = 10

	userData, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, util.New(404, "USER_NOT_FOUND", "User not found", "", nil)
		}
		return nil, util.New(500, "USER_FETCH_FAILED", "Failed to retrieve user data", err.Error(), nil)
	}

	userFollowing, err := s.followRepo.GetFollowingByUserIDPaginated(ctx, userData.ID, limit, cursorID)
	if err != nil {
		return nil, util.New(500, "USER_CONNECTIONS_FETCH_FAILED", "Failed to retrieve user connections", err.Error(), nil)
	}

	var followingDTO []*dto.UserConnection
	for _, itemFollowing := range userFollowing {
		followingDTO = append(followingDTO, &dto.UserConnection{
			UserID:         itemFollowing.User.ID,
			Username:       itemFollowing.User.Username,
			FullName:       itemFollowing.User.FullName,
			ProfilePicture: itemFollowing.User.Profile.ProfilePicture,
			FollowID:       itemFollowing.Follow.ID,
			Status:         "offline",
			Relation:       "following",
		})
	}
	return &dto.GetUserConnectionsFollowingResponse{
		Following: followingDTO,
	}, nil
}
