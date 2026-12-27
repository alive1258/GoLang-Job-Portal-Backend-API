package usecase

import (
	"context"

	"job-portal-backend/internal/repository"
)

type AnalyticsUsecase struct {
	userRepo    repository.UserRepository
	jobRepo     repository.JobRepository
	appRepo     repository.ApplicationRepository
	companyRepo repository.CompanyRepository
}

func NewAnalyticsUsecase(userRepo repository.UserRepository, jobRepo repository.JobRepository, appRepo repository.ApplicationRepository, companyRepo repository.CompanyRepository) *AnalyticsUsecase {
	return &AnalyticsUsecase{
		userRepo:    userRepo,
		jobRepo:     jobRepo,
		appRepo:     appRepo,
		companyRepo: companyRepo,
	}
}

type DashboardStats struct {
	TotalUsers        int64 `json:"total_users"`
	TotalJobs         int64 `json:"total_jobs"`
	TotalApplications int64 `json:"total_applications"`
	TotalCompanies    int64 `json:"total_companies"`
}

func (u *AnalyticsUsecase) Dashboard(ctx context.Context) (*DashboardStats, error) {
	users, _, _ := u.userRepo.List(ctx, 1, 1)
	companies, _, _ := u.companyRepo.List(ctx, 1, 1)
	jobs, _, _ := u.jobRepo.Search(ctx, repository.JobFilter{Page: 1, Limit: 1})
	apps, _ := u.appRepo.Count(ctx)

	// Re-fetch counts properly
	usersCount := int64(len(users))
	_ = usersCount
	// Simpler approach:
	allUsers, totalUsers, _ := u.userRepo.List(ctx, 1, 100000)
	_, _ = allUsers, totalUsers
	_ = companies
	_ = jobs

	totalCompanies, _ := func() (int64, error) {
		_, t, err := u.companyRepo.List(ctx, 1, 1)
		return t, err
	}()
	totalJobs, _ := func() (int64, error) {
		_, t, err := u.jobRepo.Search(ctx, repository.JobFilter{Page: 1, Limit: 1})
		return t, err
	}()

	return &DashboardStats{
		TotalUsers:        totalUsers,
		TotalJobs:         totalJobs,
		TotalApplications: apps,
		TotalCompanies:    totalCompanies,
	}, nil
}