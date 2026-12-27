package repository

import (
	"context"

	"job-portal-backend/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uint) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, page, limit int) ([]domain.User, int64, error)
}

type CandidateRepository interface {
	Create(ctx context.Context, profile *domain.CandidateProfile) error
	FindByID(ctx context.Context, id uint) (*domain.CandidateProfile, error)
	FindByUserID(ctx context.Context, userID uint) (*domain.CandidateProfile, error)
	Update(ctx context.Context, profile *domain.CandidateProfile) error
	List(ctx context.Context, page, limit int) ([]domain.CandidateProfile, int64, error)
}

type CompanyRepository interface {
	Create(ctx context.Context, company *domain.Company) error
	FindByID(ctx context.Context, id uint) (*domain.Company, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Company, error)
	Update(ctx context.Context, company *domain.Company) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, page, limit int) ([]domain.Company, int64, error)
	FindByOwnerID(ctx context.Context, ownerID uint) ([]domain.Company, error)
}

type JobRepository interface {
	Create(ctx context.Context, job *domain.Job) error
	FindByID(ctx context.Context, id uint) (*domain.Job, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Job, error)
	Update(ctx context.Context, job *domain.Job) error
	Delete(ctx context.Context, id uint) error
	Search(ctx context.Context, filter JobFilter) ([]domain.Job, int64, error)
	FindByCompanyID(ctx context.Context, companyID uint, page, limit int) ([]domain.Job, int64, error)
}

type JobFilter struct {
	Keyword        string
	Location       string
	EmploymentType string
	WorkplaceType  string
	ExperienceLevel string
	SalaryMin      float64
	SalaryMax      float64
	CompanyID      uint
	Page           int
	Limit          int
}

type ApplicationRepository interface {
	Create(ctx context.Context, app *domain.Application) error
	FindByID(ctx context.Context, id uint) (*domain.Application, error)
	FindByJobAndCandidate(ctx context.Context, jobID, candidateID uint) (*domain.Application, error)
	Update(ctx context.Context, app *domain.Application) error
	ListByCandidate(ctx context.Context, candidateID uint, page, limit int) ([]domain.Application, int64, error)
	ListByJob(ctx context.Context, jobID uint, page, limit int) ([]domain.Application, int64, error)
	Count(ctx context.Context) (int64, error)
}

type ResumeRepository interface {
	Create(ctx context.Context, resume *domain.Resume) error
	FindByID(ctx context.Context, id uint) (*domain.Resume, error)
	ListByCandidate(ctx context.Context, candidateID uint) ([]domain.Resume, error)
	Update(ctx context.Context, resume *domain.Resume) error
	Delete(ctx context.Context, id uint) error
	SetDefault(ctx context.Context, candidateID, resumeID uint) error
}

type SkillRepository interface {
	Create(ctx context.Context, skill *domain.Skill) error
	FindByName(ctx context.Context, name string) (*domain.Skill, error)
	List(ctx context.Context) ([]domain.Skill, error)
	AddCandidateSkill(ctx context.Context, cs *domain.CandidateSkill) error
	RemoveCandidateSkill(ctx context.Context, candidateID, skillID uint) error
	AddJobSkill(ctx context.Context, js *domain.JobSkill) error
}

type EducationRepository interface {
	Create(ctx context.Context, edu *domain.Education) error
	FindByID(ctx context.Context, id uint) (*domain.Education, error)
	Update(ctx context.Context, edu *domain.Education) error
	Delete(ctx context.Context, id uint) error
}

type ExperienceRepository interface {
	Create(ctx context.Context, exp *domain.Experience) error
	FindByID(ctx context.Context, id uint) (*domain.Experience, error)
	Update(ctx context.Context, exp *domain.Experience) error
	Delete(ctx context.Context, id uint) error
}

type InterviewRepository interface {
	Create(ctx context.Context, interview *domain.Interview) error
	FindByID(ctx context.Context, id uint) (*domain.Interview, error)
	Update(ctx context.Context, interview *domain.Interview) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, page, limit int) ([]domain.Interview, int64, error)
	ListByApplication(ctx context.Context, applicationID uint) ([]domain.Interview, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, notif *domain.Notification) error
	FindByID(ctx context.Context, id uint) (*domain.Notification, error)
	ListByUser(ctx context.Context, userID uint, page, limit int) ([]domain.Notification, int64, error)
	MarkAsRead(ctx context.Context, id, userID uint) error
	MarkAllAsRead(ctx context.Context, userID uint) error
	Delete(ctx context.Context, id, userID uint) error
}

type SavedJobRepository interface {
	Create(ctx context.Context, saved *domain.SavedJob) error
	Delete(ctx context.Context, candidateID, jobID uint) error
	ListByCandidate(ctx context.Context, candidateID uint, page, limit int) ([]domain.SavedJob, int64, error)
	Exists(ctx context.Context, candidateID, jobID uint) (bool, error)
}

type ReviewRepository interface {
	Create(ctx context.Context, review *domain.CompanyReview) error
	ListByCompany(ctx context.Context, companyID uint, page, limit int) ([]domain.CompanyReview, int64, error)
}

type JobAlertRepository interface {
	Create(ctx context.Context, alert *domain.JobAlert) error
	FindByID(ctx context.Context, id uint) (*domain.JobAlert, error)
	Update(ctx context.Context, alert *domain.JobAlert) error
	Delete(ctx context.Context, id uint) error
	ListByCandidate(ctx context.Context, candidateID uint) ([]domain.JobAlert, error)
	ListActive(ctx context.Context) ([]domain.JobAlert, error)
}

type ReportRepository interface {
	Create(ctx context.Context, report *domain.Report) error
	FindByID(ctx context.Context, id uint) (*domain.Report, error)
	Update(ctx context.Context, report *domain.Report) error
	List(ctx context.Context, page, limit int) ([]domain.Report, int64, error)
}