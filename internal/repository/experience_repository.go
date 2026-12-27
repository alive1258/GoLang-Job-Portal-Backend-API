package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type experienceRepository struct {
	db *gorm.DB
}

func NewExperienceRepository(db *gorm.DB) ExperienceRepository {
	return &experienceRepository{db: db}
}

func (r *experienceRepository) Create(ctx context.Context, exp *domain.Experience) error {
	return r.db.WithContext(ctx).Create(exp).Error
}

func (r *experienceRepository) FindByID(ctx context.Context, id uint) (*domain.Experience, error) {
	var exp domain.Experience
	err := r.db.WithContext(ctx).First(&exp, id).Error
	if err != nil {
		return nil, err
	}
	return &exp, nil
}

func (r *experienceRepository) Update(ctx context.Context, exp *domain.Experience) error {
	return r.db.WithContext(ctx).Save(exp).Error
}

func (r *experienceRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Experience{}, id).Error
}