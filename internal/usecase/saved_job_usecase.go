package usecase

import (
	"context"
	"errors"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/repository"
)

type SavedJobUsecase struct {
	savedRepo     repository.SavedJobRepository
	jobRepo       repository.JobRepository
	candidateRepo repository.CandidateRepository
}

func NewSavedJobUsecase(savedRepo repository.SavedJobRepository, jobRepo repository.JobRepository, candidateRepo repository.CandidateRepository) *SavedJobUsecase {
	return &SavedJobUsecase{savedRepo: savedRepo, jobRepo: jobRepo, candidateRepo: candidateRepo}
}

func (u *SavedJobUsecase) Save(ctx context.Context, userID, jobID uint) error {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	_, err = u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return errors.New("job not found")
	}
	exists, _ := u.savedRepo.Exists(ctx, candidate.ID, jobID)
	if exists {
		return errors.New("already saved")
	}
	return u.savedRepo.Create(ctx, &domain.SavedJob{CandidateID: candidate.ID, JobID: jobID})
}

func (u *SavedJobUsecase) Unsave(ctx context.Context, userID, jobID uint) error {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	return u.savedRepo.Delete(ctx, candidate.ID, jobID)
}

func (u *SavedJobUsecase) List(ctx context.Context, userID uint, page, limit int) ([]domain.SavedJob, int64, error) {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	return u.savedRepo.ListByCandidate(ctx, candidate.ID, page, limit)
}