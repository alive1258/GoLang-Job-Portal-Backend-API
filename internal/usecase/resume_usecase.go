package usecase

import (
	"context"
	"errors"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/infrastructure/storage"
	"job-portal-backend/internal/repository"
)

type ResumeUsecase struct {
	resumeRepo    repository.ResumeRepository
	candidateRepo repository.CandidateRepository
	storage       *storage.S3Storage
}

func NewResumeUsecase(resumeRepo repository.ResumeRepository, candidateRepo repository.CandidateRepository, storage *storage.S3Storage) *ResumeUsecase {
	return &ResumeUsecase{resumeRepo: resumeRepo, candidateRepo: candidateRepo, storage: storage}
}

func (u *ResumeUsecase) Upload(ctx context.Context, userID uint, filename string, data []byte) (*domain.Resume, error) {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("candidate profile not found")
	}
	var fileURL string
	if u.storage != nil {
		fileURL, err = u.storage.Upload(ctx, "resumes", data, "application/pdf")
		if err != nil {
			return nil, err
		}
	} else {
		fileURL = "/uploads/" + filename
	}
	resume := &domain.Resume{
		CandidateID:      candidate.ID,
		FileURL:          fileURL,
		OriginalFilename: filename,
		IsDefault:        false,
	}
	if err := u.resumeRepo.Create(ctx, resume); err != nil {
		return nil, err
	}
	return resume, nil
}

func (u *ResumeUsecase) List(ctx context.Context, userID uint) ([]domain.Resume, error) {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("candidate profile not found")
	}
	return u.resumeRepo.ListByCandidate(ctx, candidate.ID)
}

func (u *ResumeUsecase) GetByID(ctx context.Context, userID, id uint) (*domain.Resume, error) {
	resume, err := u.resumeRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil || candidate.ID != resume.CandidateID {
		return nil, errors.New("unauthorized")
	}
	return resume, nil
}

func (u *ResumeUsecase) SetDefault(ctx context.Context, userID, resumeID uint) error {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	return u.resumeRepo.SetDefault(ctx, candidate.ID, resumeID)
}

func (u *ResumeUsecase) Delete(ctx context.Context, userID, resumeID uint) error {
	resume, err := u.resumeRepo.FindByID(ctx, resumeID)
	if err != nil {
		return err
	}
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil || candidate.ID != resume.CandidateID {
		return errors.New("unauthorized")
	}
	return u.resumeRepo.Delete(ctx, resumeID)
}