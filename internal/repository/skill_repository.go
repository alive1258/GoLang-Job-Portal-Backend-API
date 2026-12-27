package repository

import (
	"context"

	"job-portal-backend/internal/domain"

	"gorm.io/gorm"
)

type skillRepository struct {
	db *gorm.DB
}

func NewSkillRepository(db *gorm.DB) SkillRepository {
	return &skillRepository{db: db}
}

func (r *skillRepository) Create(ctx context.Context, skill *domain.Skill) error {
	return r.db.WithContext(ctx).Create(skill).Error
}

func (r *skillRepository) FindByName(ctx context.Context, name string) (*domain.Skill, error) {
	var skill domain.Skill
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&skill).Error
	if err != nil {
		return nil, err
	}
	return &skill, nil
}

func (r *skillRepository) List(ctx context.Context) ([]domain.Skill, error) {
	var skills []domain.Skill
	err := r.db.WithContext(ctx).Find(&skills).Error
	return skills, err
}

func (r *skillRepository) AddCandidateSkill(ctx context.Context, cs *domain.CandidateSkill) error {
	return r.db.WithContext(ctx).Create(cs).Error
}

func (r *skillRepository) RemoveCandidateSkill(ctx context.Context, candidateID, skillID uint) error {
	return r.db.WithContext(ctx).Where("candidate_id = ? AND skill_id = ?", candidateID, skillID).Delete(&domain.CandidateSkill{}).Error
}

func (r *skillRepository) AddJobSkill(ctx context.Context, js *domain.JobSkill) error {
	return r.db.WithContext(ctx).Create(js).Error
}