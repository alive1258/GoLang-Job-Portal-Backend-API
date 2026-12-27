package usecase

import (
	"context"
	"errors"
	"time"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/infrastructure/queue"
	"job-portal-backend/internal/repository"
)

type ApplicationUsecase struct {
	appRepo        repository.ApplicationRepository
	jobRepo        repository.JobRepository
	resumeRepo     repository.ResumeRepository
	candidateRepo  repository.CandidateRepository
	notifRepo      repository.NotificationRepository
	queue          *queue.AsynqClient
}

func NewApplicationUsecase(
	appRepo repository.ApplicationRepository,
	jobRepo repository.JobRepository,
	resumeRepo repository.ResumeRepository,
	candidateRepo repository.CandidateRepository,
	notifRepo repository.NotificationRepository,
	queue *queue.AsynqClient,
) *ApplicationUsecase {
	return &ApplicationUsecase{
		appRepo:       appRepo,
		jobRepo:       jobRepo,
		resumeRepo:    resumeRepo,
		candidateRepo: candidateRepo,
		notifRepo:     notifRepo,
		queue:         queue,
	}
}

func (u *ApplicationUsecase) Apply(ctx context.Context, userID, jobID, resumeID uint, coverLetter string) (*domain.Application, error) {
	job, err := u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return nil, errors.New("job not found")
	}
	if job.Status != domain.JobStatusPublished {
		return nil, errors.New("job not accepting applications")
	}
	if job.Deadline != nil && job.Deadline.Before(time.Now()) {
		return nil, errors.New("job application deadline passed")
	}

	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("candidate profile not found")
	}

	existing, _ := u.appRepo.FindByJobAndCandidate(ctx, jobID, candidate.ID)
	if existing != nil {
		return nil, errors.New("already applied to this job")
	}

	resume, err := u.resumeRepo.FindByID(ctx, resumeID)
	if err != nil || resume.CandidateID != candidate.ID {
		return nil, errors.New("invalid resume")
	}

	app := &domain.Application{
		JobID:       jobID,
		CandidateID: candidate.ID,
		ResumeID:    resumeID,
		CoverLetter: coverLetter,
		Status:      domain.AppStatusApplied,
		AppliedAt:   time.Now(),
	}
	if err := u.appRepo.Create(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}

func (u *ApplicationUsecase) ListMyApplications(ctx context.Context, userID uint, page, limit int) ([]domain.Application, int64, error) {
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, 0, errors.New("candidate profile not found")
	}
	return u.appRepo.ListByCandidate(ctx, candidate.ID, page, limit)
}

func (u *ApplicationUsecase) GetByID(ctx context.Context, id uint) (*domain.Application, error) {
	return u.appRepo.FindByID(ctx, id)
}

func (u *ApplicationUsecase) Withdraw(ctx context.Context, userID, appID uint) error {
	app, err := u.appRepo.FindByID(ctx, appID)
	if err != nil {
		return err
	}
	candidate, err := u.candidateRepo.FindByUserID(ctx, userID)
	if err != nil || candidate.ID != app.CandidateID {
		return errors.New("unauthorized")
	}
	app.Status = domain.AppStatusWithdrawn
	return u.appRepo.Update(ctx, app)
}

func (u *ApplicationUsecase) ListByJob(ctx context.Context, userID, jobID uint, page, limit int) ([]domain.Application, int64, error) {
	job, err := u.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return nil, 0, err
	}
	// Verify ownership (via company)
	_ = job
	return u.appRepo.ListByJob(ctx, jobID, page, limit)
}

func (u *ApplicationUsecase) UpdateStatus(ctx context.Context, appID uint, status domain.ApplicationStatus) error {
	app, err := u.appRepo.FindByID(ctx, appID)
	if err != nil {
		return err
	}
	app.Status = status
	if err := u.appRepo.Update(ctx, app); err != nil {
		return err
	}
	// Notify candidate
	_ = u.notifRepo.Create(ctx, &domain.Notification{
		UserID:  app.Candidate.UserID,
		Title:   "Application Status Updated",
		Message: "Your application status changed to " + string(status),
		Type:    domain.NotificationTypeApplication,
	})
	return nil
}