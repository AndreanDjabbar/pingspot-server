package repository

import (
	"context"
	reportModel "pingspot/internal/modules/report_service/model"

	"gorm.io/gorm"
)

type ReportImageRepository interface {
	WithTX(tx *gorm.DB) ReportImageRepository
	Create(ctx context.Context, images *reportModel.ReportImage, tx *gorm.DB) error
	Update(ctx context.Context, images *reportModel.ReportImage) (*reportModel.ReportImage, error)
	GetByReportID(ctx context.Context, reportID uint) (*reportModel.ReportImage, error)
}

type reportImageRepository struct {
	db *gorm.DB
}

func NewReportImageRepository(db *gorm.DB) ReportImageRepository {
	return &reportImageRepository{db: db}
}

func (r *reportImageRepository) WithTX(tx *gorm.DB) ReportImageRepository {
	return &reportImageRepository{
		db: tx,
	}
}

func (r *reportImageRepository) Create(ctx context.Context, images *reportModel.ReportImage, tx *gorm.DB) error {
	if tx != nil {
		return tx.WithContext(ctx).Create(images).Error
	}
	return r.db.WithContext(ctx).Create(images).Error
}

func (r *reportImageRepository) Update(ctx context.Context, images *reportModel.ReportImage) (*reportModel.ReportImage, error) {
	if err := r.db.WithContext(ctx).Save(images).Error; err != nil {
		return nil, err
	}
	return images, nil
}

func (r *reportImageRepository) GetByReportID(ctx context.Context, reportID uint) (*reportModel.ReportImage, error) {
	var images reportModel.ReportImage
	if err := r.db.WithContext(ctx).Where("report_id = ?", reportID).First(&images).Error; err != nil {
		return nil, err
	}
	return &images, nil
}
