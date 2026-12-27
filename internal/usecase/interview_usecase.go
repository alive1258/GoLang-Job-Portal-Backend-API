package usecase

import (
	"context"
	"time"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/repository"
)

type InterviewUsecase struct {
	interviewRepo repository.InterviewRepository
	appRepo       repository.ApplicationRepository
	notifRepo     repository.NotificationRepository
}

func NewInterviewUsecase(interviewRepo repository.InterviewRepository, appRepo repository.ApplicationRepository, notifRepo repository.NotificationRepository) *InterviewUsecase {
	return &InterviewUsecase{interviewRepo: interviewRepo, appRepo: appRepo, notifRepo: notifRepo}
}

type CreateInterviewInput struct {
	ApplicationID  uint
	InterviewType  domain.InterviewType
	ScheduledAt    time.Time
	LocationOrLink string
}

func (u *InterviewUsecase) Schedule(ctx context.Context, input CreateInterviewInput) (*domain.Interview, error) {
	app, err := u.appRepo.FindByID(ctx, input.ApplicationID)
	if err != nil {
		return nil, err
	}
	interview := &domain.Interview{
		ApplicationID:  input.ApplicationID,
		InterviewType:  input.InterviewType,
		ScheduledAt:    input.ScheduledAt,
		LocationOrLink: input.LocationOrLink,
		Status:         domain.InterviewStatusScheduled,
	}
	if err := u.interviewRepo.Create(ctx, interview); err != nil {
		return nil, err
	}
	_ = u.notifRepo.Create(ctx, &domain.Notification{
		UserID:  app.Candidate.UserID,
		Title:   "Interview Scheduled",
		Message: "Interview scheduled for " + input.ScheduledAt.Format(time.RFC1123),
		Type:    domain.NotificationTypeInterview,
	})
	return interview, nil
}

func (u *InterviewUsecase) List(ctx context.Context, page, limit int) ([]domain.Interview, int64, error) {
	return u.interviewRepo.List(ctx, page, limit)
}

func (u *InterviewUsecase) GetByID(ctx context.Context, id uint) (*domain.Interview, error) {
	return u.interviewRepo.FindByID(ctx, id)
}

func (u *InterviewUsecase) Update(ctx context.Context, id uint, input CreateInterviewInput) (*domain.Interview, error) {
	interview, err := u.interviewRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	interview.InterviewType = input.InterviewType
	interview.ScheduledAt = input.ScheduledAt
	interview.LocationOrLink = input.LocationOrLink
	if err := u.interviewRepo.Update(ctx, interview); err != nil {
		return nil, err
	}
	return interview, nil
}

func (u *InterviewUsecase) UpdateStatus(ctx context.Context, id uint, status domain.InterviewStatus, feedback string) error {
	interview, err := u.interviewRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	interview.Status = status
	interview.Feedback = feedback
	return u.interviewRepo.Update(ctx, interview)
}

func (u *InterviewUsecase) Cancel(ctx context.Context, id uint) error {
	interview, err := u.interviewRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	interview.Status = domain.InterviewStatusCancelled
	return u.interviewRepo.Update(ctx, interview)
}