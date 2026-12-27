package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type savedJobRepository struct {
	db *gorm.DB
}

func NewSavedJobRepository(db *gorm.DB) SavedJobRepository {
	return &savedJobRepository{db: db}
}

func (r *savedJobRepository) Create(ctx context.Context, saved *domain.SavedJob) error {
	return r.db.WithContext(ctx).Create(saved).Error
}

func (r *savedJobRepository) Delete(ctx context.Context, candidateID, jobID uint) error {
	return r.db.WithContext(ctx).
		Where("candidate_id = ? AND job_id = ?", candidateID, jobID).
		Delete(&domain.SavedJob{}).Error
}

func (r *savedJobRepository) ListByCandidate(ctx context.Context, candidateID uint, page, limit int) ([]domain.SavedJob, int64, error) {
	var jobs []domain.SavedJob
	var total int64
	offset := (page - 1) * limit
	query := r.db.WithContext(ctx).Model(&domain.SavedJob{}).Where("candidate_id = ?", candidateID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Preload("Job").Preload("Job.Company").Order("created_at DESC").Offset(offset).Limit(limit).Find(&jobs).Error; err != nil {
		return nil, 0, err
	}
	return jobs, total, nil
}

func (r *savedJobRepository) Exists(ctx context.Context, candidateID, jobID uint) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.SavedJob{}).
		Where("candidate_id = ? AND job_id = ?", candidateID, jobID).
		Count(&count).Error
	return count > 0, err
}