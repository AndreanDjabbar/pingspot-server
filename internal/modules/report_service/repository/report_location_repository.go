package repository

import (
	"context"
	reportModel "pingspot/internal/modules/report_service/model"

	"gorm.io/gorm"
)

type ReportLocationRepository interface {
	WithTX(tx *gorm.DB) ReportLocationRepository
	Create(ctx context.Context, location *reportModel.ReportLocation, tx *gorm.DB) error
	Update(ctx context.Context, location *reportModel.ReportLocation) (*reportModel.ReportLocation, error)
	GetByReportID(ctx context.Context, reportID uint) (*reportModel.ReportLocation, error)
}

type reportLocationRepository struct {
	db *gorm.DB
}

func NewReportLocationRepository(db *gorm.DB) ReportLocationRepository {
	return &reportLocationRepository{db: db}
}

func (r *reportLocationRepository) WithTX(tx *gorm.DB) ReportLocationRepository {
	return &reportLocationRepository{
		db: tx,
	}
}

func (r *reportLocationRepository) Create(ctx context.Context, location *reportModel.ReportLocation, tx *gorm.DB) error {
	if tx != nil {
		return tx.WithContext(ctx).Create(location).Error
	}
	return r.db.WithContext(ctx).Create(location).Error
}

func (r *reportLocationRepository) Update(ctx context.Context, location *reportModel.ReportLocation) (*reportModel.ReportLocation, error) {
	if err := r.db.WithContext(ctx).Save(location).Error; err != nil {
		return nil, err
	}
	return location, nil
}

func (r *reportLocationRepository) GetByReportID(ctx context.Context, reportID uint) (*reportModel.ReportLocation, error) {
	var location reportModel.ReportLocation
	if err := r.db.WithContext(ctx).Where("report_id = ?", reportID).First(&location).Error; err != nil {
		return nil, err
	}
	return &location, nil
}
