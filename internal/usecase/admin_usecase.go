package usecase

import (
	"context"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/repository"
)

type AdminUsecase struct {
	userRepo    repository.UserRepository
	companyRepo repository.CompanyRepository
	jobRepo     repository.JobRepository
	reportRepo  repository.ReportRepository
}

func NewAdminUsecase(userRepo repository.UserRepository, companyRepo repository.CompanyRepository, jobRepo repository.JobRepository, reportRepo repository.ReportRepository) *AdminUsecase {
	return &AdminUsecase{
		userRepo:    userRepo,
		companyRepo: companyRepo,
		jobRepo:     jobRepo,
		reportRepo:  reportRepo,
	}
}

func (u *AdminUsecase) UpdateUserStatus(ctx context.Context, userID uint, status domain.UserStatus) error {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	user.Status = status
	return u.userRepo.Update(ctx, user)
}

func (u *AdminUsecase) VerifyCompany(ctx context.Context, companyID uint, status domain.VerificationStatus) error {
	company, err := u.companyRepo.FindByID(ctx, companyID)
	if err != nil {
		return err
	}
	company.VerificationStatus = status
	return u.companyRepo.Update(ctx, company)
}

func (u *AdminUsecase) ModerateJob(ctx context.Context, jobID uint, status domain.JobStatus) error {
	job, err := u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return err
	}
	job.Status = status
	return u.jobRepo.Update(ctx, job)
}

func (u *AdminUsecase) ResolveReport(ctx context.Context, reportID uint, status domain.ReportStatus) error {
	report, err := u.reportRepo.FindByID(ctx, reportID)
	if err != nil {
		return err
	}
	report.Status = status
	return u.reportRepo.Update(ctx, report)
}

func (u *AdminUsecase) ListUsers(ctx context.Context, page, limit int) ([]domain.User, int64, error) {
	return u.userRepo.List(ctx, page, limit)
}

func (u *AdminUsecase) ListCompanies(ctx context.Context, page, limit int) ([]domain.Company, int64, error) {
	return u.companyRepo.List(ctx, page, limit)
}

func (u *AdminUsecase) ListReports(ctx context.Context, page, limit int) ([]domain.Report, int64, error) {
	return u.reportRepo.List(ctx, page, limit)
}