package repository

import (
	"context"
	reportModel "pingspot/internal/modules/report_service/model"

	"gorm.io/gorm"
)

type ReportReactionRepository interface {
	WithTX(tx *gorm.DB) ReportReactionRepository
	GetByUserReportID(ctx context.Context, userID, reportID uint) (*reportModel.ReportReaction, error)
	Create(ctx context.Context, reaction *reportModel.ReportReaction) (*reportModel.ReportReaction, error)
	Update(ctx context.Context, reaction *reportModel.ReportReaction) (*reportModel.ReportReaction, error)
	Delete(ctx context.Context, reaction *reportModel.ReportReaction) error
	GetLikeReactionCount(ctx context.Context, reportID uint) (int64, error)
	GetDislikeReactionCount(ctx context.Context, reportID uint) (int64, error)
}

type reportReactionRepository struct {
	db *gorm.DB
}

func NewReportReactionRepository(db *gorm.DB) ReportReactionRepository {
	return &reportReactionRepository{db: db}
}

func (r *reportReactionRepository) WithTX(tx *gorm.DB) ReportReactionRepository {
	return &reportReactionRepository{
		db: tx,
	}
}

func (r *reportReactionRepository) GetByUserReportID(ctx context.Context, userID, reportID uint) (*reportModel.ReportReaction, error) {
	var reaction reportModel.ReportReaction
	if err := r.db.WithContext(ctx).Where("user_id = ? AND report_id = ?", userID, reportID).First(&reaction).Error; err != nil {
		return nil, err
	}
	return &reaction, nil
}

func (r *reportReactionRepository) Create(ctx context.Context, reaction *reportModel.ReportReaction) (*reportModel.ReportReaction, error) {
	if err := r.db.WithContext(ctx).Create(reaction).Error; err != nil {
		return nil, err
	}
	return reaction, nil
}

func (r *reportReactionRepository) Update(ctx context.Context, reaction *reportModel.ReportReaction) (*reportModel.ReportReaction, error) {
	if err := r.db.WithContext(ctx).Save(reaction).Error; err != nil {
		return nil, err
	}
	return reaction, nil
}

func (r *reportReactionRepository) Delete(ctx context.Context, reaction *reportModel.ReportReaction) error {
	if err := r.db.WithContext(ctx).Delete(reaction).Error; err != nil {
		return err
	}
	return nil
}

func (r *reportReactionRepository) GetLikeReactionCount(ctx context.Context, reportID uint) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&reportModel.ReportReaction{}).
		Where("report_id = ? AND type = ?", reportID, reportModel.Like).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *reportReactionRepository) GetDislikeReactionCount(ctx context.Context, reportID uint) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&reportModel.ReportReaction{}).
		Where("report_id = ? AND type = ?", reportID, reportModel.Dislike).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
