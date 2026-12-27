package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type applicationRepository struct {
	db *gorm.DB
}

func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &applicationRepository{db: db}
}

func (r *applicationRepository) Create(ctx context.Context, app *domain.Application) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *applicationRepository) FindByID(ctx context.Context, id uint) (*domain.Application, error) {
	var app domain.Application
	err := r.db.WithContext(ctx).
		Preload("Job").
		Preload("Job.Company").
		Preload("Candidate").
		Preload("Candidate.User").
		Preload("Resume").
		First(&app, id).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *applicationRepository) FindByJobAndCandidate(ctx context.Context, jobID, candidateID uint) (*domain.Application, error) {
	var app domain.Application
	err := r.db.WithContext(ctx).
		Where("job_id = ? AND candidate_id = ?", jobID, candidateID).
		First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *applicationRepository) Update(ctx context.Context, app *domain.Application) error {
	return r.db.WithContext(ctx).Save(app).Error
}

func (r *applicationRepository) ListByCandidate(ctx context.Context, candidateID uint, page, limit int) ([]domain.Application, int64, error) {
	var apps []domain.Application
	var total int64
	offset := (page - 1) * limit
	query := r.db.WithContext(ctx).Model(&domain.Application{}).Where("candidate_id = ?", candidateID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Preload("Job").Preload("Job.Company").Order("applied_at DESC").Offset(offset).Limit(limit).Find(&apps).Error; err != nil {
		return nil, 0, err
	}
	return apps, total, nil
}

func (r *applicationRepository) ListByJob(ctx context.Context, jobID uint, page, limit int) ([]domain.Application, int64, error) {
	var apps []domain.Application
	var total int64
	offset := (page - 1) * limit
	query := r.db.WithContext(ctx).Model(&domain.Application{}).Where("job_id = ?", jobID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Preload("Candidate.User").Preload("Resume").Order("applied_at DESC").Offset(offset).Limit(limit).Find(&apps).Error; err != nil {
		return nil, 0, err
	}
	return apps, total, nil
}

func (r *applicationRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&domain.Application{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}