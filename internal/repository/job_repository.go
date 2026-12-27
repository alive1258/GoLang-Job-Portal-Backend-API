package repository

import (
	"context"
	"strings"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type jobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) JobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) Create(ctx context.Context, job *domain.Job) error {
	return r.db.WithContext(ctx).Create(job).Error
}

func (r *jobRepository) FindByID(ctx context.Context, id uint) (*domain.Job, error) {
	var job domain.Job
	err := r.db.WithContext(ctx).
		Preload("Company").
		Preload("JobSkills.Skill").
		First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) FindBySlug(ctx context.Context, slug string) (*domain.Job, error) {
	var job domain.Job
	err := r.db.WithContext(ctx).
		Preload("Company").
		Preload("JobSkills.Skill").
		Where("slug = ?", slug).
		First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) Update(ctx context.Context, job *domain.Job) error {
	return r.db.WithContext(ctx).Save(job).Error
}

func (r *jobRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Job{}, id).Error
}

func (r *jobRepository) Search(ctx context.Context, filter JobFilter) ([]domain.Job, int64, error) {
	var jobs []domain.Job
	var total int64
	query := r.db.WithContext(ctx).Model(&domain.Job{}).
		Preload("Company").
		Preload("JobSkills.Skill").
		Where("status = ?", domain.JobStatusPublished)

	if filter.Keyword != "" {
		kw := "%" + strings.ToLower(filter.Keyword) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ?", kw, kw)
	}
	if filter.Location != "" {
		query = query.Where("LOWER(location) LIKE ?", "%"+strings.ToLower(filter.Location)+"%")
	}
	if filter.EmploymentType != "" {
		query = query.Where("employment_type = ?", filter.EmploymentType)
	}
	if filter.WorkplaceType != "" {
		query = query.Where("workplace_type = ?", filter.WorkplaceType)
	}
	if filter.ExperienceLevel != "" {
		query = query.Where("experience_level = ?", filter.ExperienceLevel)
	}
	if filter.SalaryMin > 0 {
		query = query.Where("salary_min >= ?", filter.SalaryMin)
	}
	if filter.SalaryMax > 0 {
		query = query.Where("salary_max <= ?", filter.SalaryMax)
	}
	if filter.CompanyID > 0 {
		query = query.Where("company_id = ?", filter.CompanyID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit
	if err := query.Order("published_at DESC").Offset(offset).Limit(filter.Limit).Find(&jobs).Error; err != nil {
		return nil, 0, err
	}
	return jobs, total, nil
}

func (r *jobRepository) FindByCompanyID(ctx context.Context, companyID uint, page, limit int) ([]domain.Job, int64, error) {
	var jobs []domain.Job
	var total int64
	offset := (page - 1) * limit
	query := r.db.WithContext(ctx).Model(&domain.Job{}).Where("company_id = ?", companyID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&jobs).Error; err != nil {
		return nil, 0, err
	}
	return jobs, total, nil
}