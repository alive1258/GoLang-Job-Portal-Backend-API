package usecase

import (
	"context"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/repository"
)

type JobAlertUsecase struct {
	alertRepo     repository.JobAlertRepository
	candidateRepo repository.CandidateRepository
}

func NewJobAlertUsecase(alertRepo repository.JobAlertRepository, candidateRepo repository.CandidateRepository) *JobAlertUsecase {
	return &JobAlertUsecase{alertRepo: alertRepo, candidateRepo: candidateRepo}
}

func (u *JobAlertUsecase) Create(ctx context.Context, userID uint, keyword, location, employmentType string) (*domain.JobAlert, error) {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	alert := &domain.JobAlert{
		CandidateID:    candidate.ID,
		Keyword:        keyword,
		Location:       location,
		EmploymentType: employmentType,
		IsActive:       true,
	}
	if err := u.alertRepo.Create(ctx, alert); err != nil {
		return nil, err
	}
	return alert, nil
}

func (u *JobAlertUsecase) List(ctx context.Context, userID uint) ([]domain.JobAlert, error) {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return u.alertRepo.ListByCandidate(ctx, candidate.ID)
}

func (u *JobAlertUsecase) Update(ctx context.Context, id uint, isActive bool) error {
	alert, err := u.alertRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	alert.IsActive = isActive
	return u.alertRepo.Update(ctx, alert)
}

func (u *JobAlertUsecase) Delete(ctx context.Context, id uint) error {
	return u.alertRepo.Delete(ctx, id)
}