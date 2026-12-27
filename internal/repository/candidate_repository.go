package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type candidateRepository struct {
	db *gorm.DB
}

func NewCandidateRepository(db *gorm.DB) CandidateRepository {
	return &candidateRepository{db: db}
}

func (r *candidateRepository) Create(ctx context.Context, profile *domain.CandidateProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *candidateRepository) FindByID(ctx context.Context, id uint) (*domain.CandidateProfile, error) {
	var profile domain.CandidateProfile
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Skills.Skill").
		Preload("Educations").
		Preload("Experiences").
		Preload("Resumes").
		First(&profile, id).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *candidateRepository) FindByUserID(ctx context.Context, userID uint) (*domain.CandidateProfile, error) {
	var profile domain.CandidateProfile
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Skills.Skill").
		Preload("Educations").
		Preload("Experiences").
		Preload("Resumes").
		Where("user_id = ?", userID).
		First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *candidateRepository) Update(ctx context.Context, profile *domain.CandidateProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

func (r *candidateRepository) List(ctx context.Context, page, limit int) ([]domain.CandidateProfile, int64, error) {
	var profiles []domain.CandidateProfile
	var total int64
	offset := (page - 1) * limit
	if err := r.db.WithContext(ctx).Model(&domain.CandidateProfile{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.db.WithContext(ctx).Preload("User").Offset(offset).Limit(limit).Find(&profiles).Error; err != nil {
		return nil, 0, err
	}
	return profiles, total, nil
}