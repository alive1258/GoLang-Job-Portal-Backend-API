package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type jobAlertRepository struct {
	db *gorm.DB
}

func NewJobAlertRepository(db *gorm.DB) JobAlertRepository {
	return &jobAlertRepository{db: db}
}

func (r *jobAlertRepository) Create(ctx context.Context, alert *domain.JobAlert) error {
	return r.db.WithContext(ctx).Create(alert).Error
}

func (r *jobAlertRepository) FindByID(ctx context.Context, id uint) (*domain.JobAlert, error) {
	var alert domain.JobAlert
	err := r.db.WithContext(ctx).First(&alert, id).Error
	if err != nil {
		return nil, err
	}
	return &alert, nil
}

func (r *jobAlertRepository) Update(ctx context.Context, alert *domain.JobAlert) error {
	return r.db.WithContext(ctx).Save(alert).Error
}

func (r *jobAlertRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.JobAlert{}, id).Error
}

func (r *jobAlertRepository) ListByCandidate(ctx context.Context, candidateID uint) ([]domain.JobAlert, error) {
	var alerts []domain.JobAlert
	err := r.db.WithContext(ctx).Where("candidate_id = ?", candidateID).Find(&alerts).Error
	return alerts, err
}

func (r *jobAlertRepository) ListActive(ctx context.Context) ([]domain.JobAlert, error) {
	var alerts []domain.JobAlert
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&alerts).Error
	return alerts, err
}