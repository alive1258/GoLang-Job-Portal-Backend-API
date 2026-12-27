package usecase

import (
	"context"
	"errors"
	"time"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/infrastructure/cache"
	"job-portal-backend/internal/pkg/slug"
	"job-portal-backend/internal/repository"
)

type JobUsecase struct {
	jobRepo     repository.JobRepository
	companyRepo repository.CompanyRepository
	skillRepo   repository.SkillRepository
	redis       *cache.RedisClient
}

func NewJobUsecase(jobRepo repository.JobRepository, companyRepo repository.CompanyRepository, skillRepo repository.SkillRepository, redis *cache.RedisClient) *JobUsecase {
	return &JobUsecase{jobRepo: jobRepo, companyRepo: companyRepo, skillRepo: skillRepo, redis: redis}
}

type CreateJobInput struct {
	CompanyID        uint
	Title            string
	Description      string
	Requirements     string
	Responsibilities string
	EmploymentType   domain.EmploymentType
	WorkplaceType    domain.WorkplaceType
	ExperienceLevel  domain.ExperienceLevel
	SalaryMin        float64
	SalaryMax        float64
	Location         string
	Deadline         *time.Time
	Skills           []string
}

func (u *JobUsecase) Create(ctx context.Context, userID uint, input CreateJobInput) (*domain.Job, error) {
	company, err := u.companyRepo.FindByID(ctx, input.CompanyID)
	if err != nil {
		return nil, errors.New("company not found")
	}
	if company.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}

	job := &domain.Job{
		CompanyID:        input.CompanyID,
		Title:            input.Title,
		Slug:             slug.GenerateUnique(input.Title),
		Description:      input.Description,
		Requirements:     input.Requirements,
		Responsibilities: input.Responsibilities,
		EmploymentType:   input.EmploymentType,
		WorkplaceType:    input.WorkplaceType,
		ExperienceLevel:  input.ExperienceLevel,
		SalaryMin:        input.SalaryMin,
		SalaryMax:        input.SalaryMax,
		Location:         input.Location,
		Deadline:         input.Deadline,
		Status:           domain.JobStatusDraft,
	}
	if err := u.jobRepo.Create(ctx, job); err != nil {
		return nil, err
	}

	for _, skillName := range input.Skills {
		skill, err := u.skillRepo.FindByName(ctx, skillName)
		if err != nil {
			skill = &domain.Skill{Name: skillName, Slug: slug.Generate(skillName)}
			_ = u.skillRepo.Create(ctx, skill)
		}
		_ = u.skillRepo.AddJobSkill(ctx, &domain.JobSkill{JobID: job.ID, SkillID: skill.ID})
	}
	return job, nil
}

func (u *JobUsecase) Search(ctx context.Context, filter repository.JobFilter) ([]domain.Job, int64, error) {
	return u.jobRepo.Search(ctx, filter)
}

func (u *JobUsecase) GetByID(ctx context.Context, id uint) (*domain.Job, error) {
	return u.jobRepo.FindByID(ctx, id)
}

func (u *JobUsecase) Update(ctx context.Context, userID, jobID uint, input CreateJobInput) (*domain.Job, error) {
	job, err := u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	company, err := u.companyRepo.FindByID(ctx, job.CompanyID)
	if err != nil || company.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}
	job.Title = input.Title
	job.Description = input.Description
	job.Requirements = input.Requirements
	job.Responsibilities = input.Responsibilities
	job.EmploymentType = input.EmploymentType
	job.WorkplaceType = input.WorkplaceType
	job.ExperienceLevel = input.ExperienceLevel
	job.SalaryMin = input.SalaryMin
	job.SalaryMax = input.SalaryMax
	job.Location = input.Location
	job.Deadline = input.Deadline
	if err := u.jobRepo.Update(ctx, job); err != nil {
		return nil, err
	}
	return job, nil
}

func (u *JobUsecase) Delete(ctx context.Context, userID, jobID uint) error {
	job, err := u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return err
	}
	company, err := u.companyRepo.FindByID(ctx, job.CompanyID)
	if err != nil || company.OwnerID != userID {
		return errors.New("unauthorized")
	}
	return u.jobRepo.Delete(ctx, jobID)
}

func (u *JobUsecase) Publish(ctx context.Context, userID, jobID uint) error {
	job, err := u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return err
	}
	company, err := u.companyRepo.FindByID(ctx, job.CompanyID)
	if err != nil || company.OwnerID != userID {
		return errors.New("unauthorized")
	}
	if company.VerificationStatus != domain.VerificationVerified {
		return errors.New("company must be verified")
	}
	now := time.Now()
	job.Status = domain.JobStatusPublished
	job.PublishedAt = &now
	return u.jobRepo.Update(ctx, job)
}

func (u *JobUsecase) Close(ctx context.Context, userID, jobID uint) error {
	job, err := u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return err
	}
	company, err := u.companyRepo.FindByID(ctx, job.CompanyID)
	if err != nil || company.OwnerID != userID {
		return errors.New("unauthorized")
	}
	job.Status = domain.JobStatusClosed
	return u.jobRepo.Update(ctx, job)
}

func (u *JobUsecase) GetByCompany(ctx context.Context, companyID uint, page, limit int) ([]domain.Job, int64, error) {
	return u.jobRepo.FindByCompanyID(ctx, companyID, page, limit)
}