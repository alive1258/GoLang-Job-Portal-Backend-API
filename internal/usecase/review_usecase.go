package usecase

import (
	"context"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/repository"
)

type ReviewUsecase struct {
	reviewRepo    repository.ReviewRepository
	companyRepo   repository.CompanyRepository
	candidateRepo repository.CandidateRepository
}

func NewReviewUsecase(reviewRepo repository.ReviewRepository, companyRepo repository.CompanyRepository, candidateRepo repository.CandidateRepository) *ReviewUsecase {
	return &ReviewUsecase{reviewRepo: reviewRepo, companyRepo: companyRepo, candidateRepo: candidateRepo}
}

func (u *ReviewUsecase) Create(ctx context.Context, userID, companyID uint, rating int, review string) (*domain.CompanyReview, error) {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	r := &domain.CompanyReview{
		CompanyID:   companyID,
		CandidateID: candidate.ID,
		Rating:      rating,
		Review:      review,
	}
	if err := u.reviewRepo.Create(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

func (u *ReviewUsecase) ListByCompany(ctx context.Context, companyID uint, page, limit int) ([]domain.CompanyReview, int64, error) {
	return u.reviewRepo.ListByCompany(ctx, companyID, page, limit)
}