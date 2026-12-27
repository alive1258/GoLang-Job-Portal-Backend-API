package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type reviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) ReviewRepository {
	return &reviewRepository{db: db}
}

func (r *reviewRepository) Create(ctx context.Context, review *domain.CompanyReview) error {
	return r.db.WithContext(ctx).Create(review).Error
}

func (r *reviewRepository) ListByCompany(ctx context.Context, companyID uint, page, limit int) ([]domain.CompanyReview, int64, error) {
	var reviews []domain.CompanyReview
	var total int64
	offset := (page - 1) * limit
	query := r.db.WithContext(ctx).Model(&domain.CompanyReview{}).Where("company_id = ?", companyID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&reviews).Error; err != nil {
		return nil, 0, err
	}
	return reviews, total, nil
}