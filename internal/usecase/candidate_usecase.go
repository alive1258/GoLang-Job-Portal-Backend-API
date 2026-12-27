package usecase

import (
	"context"
	"errors"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/repository"
)

type CandidateUsecase struct {
	candidateRepo  repository.CandidateRepository
	skillRepo      repository.SkillRepository
	educationRepo  repository.EducationRepository
	experienceRepo repository.ExperienceRepository
	userRepo       repository.UserRepository
}

func NewCandidateUsecase(
	candidateRepo repository.CandidateRepository,
	skillRepo repository.SkillRepository,
	educationRepo repository.EducationRepository,
	experienceRepo repository.ExperienceRepository,
	userRepo repository.UserRepository,
) *CandidateUsecase {
	return &CandidateUsecase{
		candidateRepo:  candidateRepo,
		skillRepo:      skillRepo,
		educationRepo:  educationRepo,
		experienceRepo: experienceRepo,
		userRepo:       userRepo,
	}
}

func (u *CandidateUsecase) GetProfile(ctx context.Context, userID uint) (*domain.CandidateProfile, error) {
	return u.candidateRepo.FindByUserID(ctx, userID)
}

func (u *CandidateUsecase) UpdateProfile(ctx context.Context, userID uint, input map[string]interface{}) (*domain.CandidateProfile, error) {
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if v, ok := input["headline"].(string); ok {
		profile.Headline = v
	}
	if v, ok := input["bio"].(string); ok {
		profile.Bio = v
	}
	if v, ok := input["location"].(string); ok {
		profile.Location = v
	}
	if v, ok := input["expected_salary"].(float64); ok {
		profile.ExpectedSalary = v
	}
	if err := u.candidateRepo.Update(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}

func (u *CandidateUsecase) AddSkill(ctx context.Context, userID uint, skillName, level string) error {
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	skill, err := u.skillRepo.FindByName(ctx, skillName)
	if err != nil {
		skill = &domain.Skill{Name: skillName, Slug: skillName}
		if err := u.skillRepo.Create(ctx, skill); err != nil {
			return err
		}
	}
	return u.skillRepo.AddCandidateSkill(ctx, &domain.CandidateSkill{
		CandidateID:      profile.ID,
		SkillID:          skill.ID,
		ProficiencyLevel: level,
	})
}

func (u *CandidateUsecase) RemoveSkill(ctx context.Context, userID, skillID uint) error {
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	return u.skillRepo.RemoveCandidateSkill(ctx, profile.ID, skillID)
}

func (u *CandidateUsecase) AddEducation(ctx context.Context, userID uint, edu *domain.Education) error {
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	edu.CandidateID = profile.ID
	return u.educationRepo.Create(ctx, edu)
}

func (u *CandidateUsecase) UpdateEducation(ctx context.Context, userID, eduID uint, input *domain.Education) error {
	edu, err := u.educationRepo.FindByID(ctx, eduID)
	if err != nil {
		return err
	}
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil || profile.ID != edu.CandidateID {
		return errors.New("unauthorized")
	}
	edu.Institution = input.Institution
	edu.Degree = input.Degree
	edu.FieldOfStudy = input.FieldOfStudy
	edu.Description = input.Description
	return u.educationRepo.Update(ctx, edu)
}

func (u *CandidateUsecase) DeleteEducation(ctx context.Context, userID, eduID uint) error {
	edu, err := u.educationRepo.FindByID(ctx, eduID)
	if err != nil {
		return err
	}
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil || profile.ID != edu.CandidateID {
		return errors.New("unauthorized")
	}
	return u.educationRepo.Delete(ctx, eduID)
}

func (u *CandidateUsecase) AddExperience(ctx context.Context, userID uint, exp *domain.Experience) error {
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	exp.CandidateID = profile.ID
	return u.experienceRepo.Create(ctx, exp)
}

func (u *CandidateUsecase) UpdateExperience(ctx context.Context, userID, expID uint, input *domain.Experience) error {
	exp, err := u.experienceRepo.FindByID(ctx, expID)
	if err != nil {
		return err
	}
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil || profile.ID != exp.CandidateID {
		return errors.New("unauthorized")
	}
	exp.CompanyName = input.CompanyName
	exp.Position = input.Position
	exp.EmploymentType = input.EmploymentType
	exp.Description = input.Description
	return u.experienceRepo.Update(ctx, exp)
}

func (u *CandidateUsecase) DeleteExperience(ctx context.Context, userID, expID uint) error {
	exp, err := u.experienceRepo.FindByID(ctx, expID)
	if err != nil {
		return err
	}
	profile, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil || profile.ID != exp.CandidateID {
		return errors.New("unauthorized")
	}
	return u.experienceRepo.Delete(ctx, expID)
}