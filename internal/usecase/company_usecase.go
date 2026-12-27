package usecase

import (
	"context"
	"errors"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/pkg/slug"
	"job-portal-backend/internal/repository"
)

type CompanyUsecase struct {
	companyRepo repository.CompanyRepository
	userRepo    repository.UserRepository
}

func NewCompanyUsecase(companyRepo repository.CompanyRepository, userRepo repository.UserRepository) *CompanyUsecase {
	return &CompanyUsecase{companyRepo: companyRepo, userRepo: userRepo}
}

type CreateCompanyInput struct {
	Name        string
	Description string
	Industry    string
	CompanySize string
	Website     string
	Location    string
}

func (u *CompanyUsecase) Create(ctx context.Context, ownerID uint, input CreateCompanyInput) (*domain.Company, error) {
	company := &domain.Company{
		OwnerID:            ownerID,
		Name:               input.Name,
		Slug:               slug.GenerateUnique(input.Name),
		Description:        input.Description,
		Industry:           input.Industry,
		CompanySize:        input.CompanySize,
		Website:            input.Website,
		Location:           input.Location,
		VerificationStatus: domain.VerificationPending,
	}
	if err := u.companyRepo.Create(ctx, company); err != nil {
		return nil, err
	}
	return company, nil
}

func (u *CompanyUsecase) List(ctx context.Context, page, limit int) ([]domain.Company, int64, error) {
	return u.companyRepo.List(ctx, page, limit)
}

func (u *CompanyUsecase) GetByID(ctx context.Context, id uint) (*domain.Company, error) {
	return u.companyRepo.FindByID(ctx, id)
}

func (u *CompanyUsecase) Update(ctx context.Context, userID, companyID uint, input CreateCompanyInput) (*domain.Company, error) {
	company, err := u.companyRepo.FindByID(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if company.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}
	company.Name = input.Name
	company.Description = input.Description
	company.Industry = input.Industry
	company.CompanySize = input.CompanySize
	company.Website = input.Website
	company.Location = input.Location
	if err := u.companyRepo.Update(ctx, company); err != nil {
		return nil, err
	}
	return company, nil
}

func (u *CompanyUsecase) Delete(ctx context.Context, userID, companyID uint) error {
	company, err := u.companyRepo.FindByID(ctx, companyID)
	if err != nil {
		return err
	}
	if company.OwnerID != userID {
		return errors.New("unauthorized")
	}
	return u.companyRepo.Delete(ctx, companyID)
}

func (u *CompanyUsecase) RequestVerification(ctx context.Context, userID, companyID uint) error {
	company, err := u.companyRepo.FindByID(ctx, companyID)
	if err != nil {
		return err
	}
	if company.OwnerID != userID {
		return errors.New("unauthorized")
	}
	company.VerificationStatus = domain.VerificationPending
	return u.companyRepo.Update(ctx, company)
}