package repository

import (
	"context"
	reportModel "pingspot/internal/modules/report_service/model"

	"gorm.io/gorm"
)

type ReportVoteRepository interface {
	WithTX(tx *gorm.DB) ReportVoteRepository
	GetByUserReportID(ctx context.Context, userID, reportID uint) (*reportModel.ReportVote, error)
	Create(ctx context.Context, vote *reportModel.ReportVote) (*reportModel.ReportVote, error)
	Update(ctx context.Context, vote *reportModel.ReportVote) (*reportModel.ReportVote, error)
	Delete(ctx context.Context, vote *reportModel.ReportVote) error
	GetReportVoteCount(ctx context.Context, voteType reportModel.ReportStatus, reportID uint) (int64, error)
	GetReportVoteCounts(ctx context.Context, reportID uint) (map[reportModel.ReportStatus]int64, error)
	GetHighestVoteType(ctx context.Context, reportID uint) (reportModel.ReportStatus, error)
	GetResolvedVoteCount(ctx context.Context, reportID uint) (int64, error)
	GetOnProgressVoteCount(ctx context.Context, reportID uint) (int64, error)
	GetTotalVoteCount(ctx context.Context, reportID uint) (int64, error)
}

type reportVoteRepository struct {
	db *gorm.DB
}

func NewReportVoteRepository(db *gorm.DB) ReportVoteRepository {
	return &reportVoteRepository{db: db}
}

func (r *reportVoteRepository) WithTX(tx *gorm.DB) ReportVoteRepository {
	return &reportVoteRepository{
		db: tx,
	}
}

func (r *reportVoteRepository) GetByUserReportID(ctx context.Context, userID, reportID uint) (*reportModel.ReportVote, error) {
	var vote reportModel.ReportVote
	if err := r.db.WithContext(ctx).Where("user_id = ? AND report_id = ?", userID, reportID).First(&vote).Error; err != nil {
		return nil, err
	}
	return &vote, nil
}

func (r *reportVoteRepository) GetTotalVoteCount(ctx context.Context, reportID uint) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&reportModel.ReportVote{}).
		Where("report_id = ?", reportID).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *reportVoteRepository) GetReportVoteCounts(ctx context.Context, reportID uint) (map[reportModel.ReportStatus]int64, error) {
	rows, err := r.db.WithContext(ctx).Model(&reportModel.ReportVote{}).
		Select("vote_type, COUNT(*) as count").
		Where("report_id = ?", reportID).
		Group("vote_type").
		Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[reportModel.ReportStatus]int64{
		reportModel.RESOLVED:     0,
		reportModel.ON_PROGRESS:  0,
	}
	for rows.Next() {
		var voteType reportModel.ReportStatus
		var count int64
		if err := rows.Scan(&voteType, &count); err != nil {
			return nil, err
		}
		counts[voteType] = count
	}
	return counts, nil
}

func (r *reportVoteRepository) GetHighestVoteType(ctx context.Context, reportID uint) (reportModel.ReportStatus, error) {
	var result struct {
		VoteType reportModel.ReportStatus
		Count    int64
	}
	if err := r.db.WithContext(ctx).Model(&reportModel.ReportVote{}).
		Select("vote_type, COUNT(*) as count").
		Where("report_id = ?", reportID).
		Group("vote_type").
		Order("count DESC").
		Limit(1).
		Scan(&result).Error; err != nil {
		return "", err
	}
	return result.VoteType, nil
}

func (r *reportVoteRepository) Create(ctx context.Context, vote *reportModel.ReportVote) (*reportModel.ReportVote, error) {
	if err := r.db.WithContext(ctx).Create(vote).Error; err != nil {
		return nil, err
	}
	return vote, nil
}

func (r *reportVoteRepository) Update(ctx context.Context, vote *reportModel.ReportVote) (*reportModel.ReportVote, error) {
	if err := r.db.WithContext(ctx).Save(vote).Error; err != nil {
		return nil, err
	}
	return vote, nil
}

func (r *reportVoteRepository) Delete(ctx context.Context, vote *reportModel.ReportVote) error {
	if err := r.db.WithContext(ctx).Delete(vote).Error; err != nil {
		return err
	}
	return nil
}

func (r *reportVoteRepository) GetResolvedVoteCount(ctx context.Context, reportID uint) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&reportModel.ReportVote{}).
		Where("report_id = ? AND vote_type = ?", reportID, reportModel.RESOLVED).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *reportVoteRepository) GetReportVoteCount(ctx context.Context, voteType reportModel.ReportStatus, reportID uint) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&reportModel.ReportVote{}).
		Where("report_id = ? AND vote_type = ?", reportID, voteType).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *reportVoteRepository) GetOnProgressVoteCount(ctx context.Context, reportID uint) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&reportModel.ReportVote{}).
		Where("report_id = ? AND vote_type = ?", reportID, reportModel.ON_PROGRESS).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}