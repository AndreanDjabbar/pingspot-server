package repository

import (
	"context"
	reportModel "pingspot/internal/modules/report_service/model"

	"gorm.io/gorm"
)

type ReportProgressRepository interface {
	WithTX(tx *gorm.DB) ReportProgressRepository
	Create(ctx context.Context, progress *reportModel.ReportProgress) (*reportModel.ReportProgress, error)
	GetByReportID(ctx context.Context, reportID uint) ([]reportModel.ReportProgress, error)
}

type reporProgressRepository struct {
	db *gorm.DB
}

func NewReportProgressRepository(db *gorm.DB) ReportProgressRepository {
	return &reporProgressRepository{db: db}
}

func (r *reporProgressRepository) WithTX(tx *gorm.DB) ReportProgressRepository {
	return &reporProgressRepository{
		db: tx,
	}
}

func (r *reporProgressRepository) Create(ctx context.Context, progress *reportModel.ReportProgress) (*reportModel.ReportProgress, error) {
	if err := r.db.WithContext(ctx).Create(progress).Error; err != nil {
		return nil, err
	}
	return progress, nil
}

func (r *reporProgressRepository) GetByReportID(ctx context.Context, reportID uint) ([]reportModel.ReportProgress, error) {
	var progresses []reportModel.ReportProgress
	if err := r.db.WithContext(ctx).Where("report_id = ?", reportID).Find(&progresses).Error; err != nil {
		return nil, err
	}
	return progresses, nil
}
