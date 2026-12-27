package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type educationRepository struct {
	db *gorm.DB
}

func NewEducationRepository(db *gorm.DB) EducationRepository {
	return &educationRepository{db: db}
}

func (r *educationRepository) Create(ctx context.Context, edu *domain.Education) error {
	return r.db.WithContext(ctx).Create(edu).Error
}

func (r *educationRepository) FindByID(ctx context.Context, id uint) (*domain.Education, error) {
	var edu domain.Education
	err := r.db.WithContext(ctx).First(&edu, id).Error
	if err != nil {
		return nil, err
	}
	return &edu, nil
}

func (r *educationRepository) Update(ctx context.Context, edu *domain.Education) error {
	return r.db.WithContext(ctx).Save(edu).Error
}

func (r *educationRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Education{}, id).Error
}