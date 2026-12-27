package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type interviewRepository struct {
	db *gorm.DB
}

func NewInterviewRepository(db *gorm.DB) InterviewRepository {
	return &interviewRepository{db: db}
}

func (r *interviewRepository) Create(ctx context.Context, interview *domain.Interview) error {
	return r.db.WithContext(ctx).Create(interview).Error
}

func (r *interviewRepository) FindByID(ctx context.Context, id uint) (*domain.Interview, error) {
	var interview domain.Interview
	err := r.db.WithContext(ctx).First(&interview, id).Error
	if err != nil {
		return nil, err
	}
	return &interview, nil
}

func (r *interviewRepository) Update(ctx context.Context, interview *domain.Interview) error {
	return r.db.WithContext(ctx).Save(interview).Error
}

func (r *interviewRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Interview{}, id).Error
}

func (r *interviewRepository) List(ctx context.Context, page, limit int) ([]domain.Interview, int64, error) {
	var interviews []domain.Interview
	var total int64
	offset := (page - 1) * limit
	if err := r.db.WithContext(ctx).Model(&domain.Interview{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&interviews).Error; err != nil {
		return nil, 0, err
	}
	return interviews, total, nil
}

func (r *interviewRepository) ListByApplication(ctx context.Context, applicationID uint) ([]domain.Interview, error) {
	var interviews []domain.Interview
	err := r.db.WithContext(ctx).Where("application_id = ?", applicationID).Find(&interviews).Error
	return interviews, err
}