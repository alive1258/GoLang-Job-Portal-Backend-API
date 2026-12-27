package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type resumeRepository struct {
	db *gorm.DB
}

func NewResumeRepository(db *gorm.DB) ResumeRepository {
	return &resumeRepository{db: db}
}

func (r *resumeRepository) Create(ctx context.Context, resume *domain.Resume) error {
	return r.db.WithContext(ctx).Create(resume).Error
}

func (r *resumeRepository) FindByID(ctx context.Context, id uint) (*domain.Resume, error) {
	var resume domain.Resume
	err := r.db.WithContext(ctx).First(&resume, id).Error
	if err != nil {
		return nil, err
	}
	return &resume, nil
}

func (r *resumeRepository) ListByCandidate(ctx context.Context, candidateID uint) ([]domain.Resume, error) {
	var resumes []domain.Resume
	err := r.db.WithContext(ctx).Where("candidate_id = ?", candidateID).Order("created_at DESC").Find(&resumes).Error
	return resumes, err
}

func (r *resumeRepository) Update(ctx context.Context, resume *domain.Resume) error {
	return r.db.WithContext(ctx).Save(resume).Error
}

func (r *resumeRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Resume{}, id).Error
}

func (r *resumeRepository) SetDefault(ctx context.Context, candidateID, resumeID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.Resume{}).Where("candidate_id = ?", candidateID).Update("is_default", false).Error; err != nil {
			return err
		}
		return tx.Model(&domain.Resume{}).Where("id = ? AND candidate_id = ?", resumeID, candidateID).Update("is_default", true).Error
	})
}