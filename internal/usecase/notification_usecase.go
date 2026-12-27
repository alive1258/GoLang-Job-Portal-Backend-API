package usecase

import (
	"context"

	"job-portal-backend/internal/domain"
	"job-portal-backend/internal/repository"
)

type NotificationUsecase struct {
	notifRepo repository.NotificationRepository
}

func NewNotificationUsecase(notifRepo repository.NotificationRepository) *NotificationUsecase {
	return &NotificationUsecase{notifRepo: notifRepo}
}

func (u *NotificationUsecase) List(ctx context.Context, userID uint, page, limit int) ([]domain.Notification, int64, error) {
	return u.notifRepo.ListByUser(ctx, userID, page, limit)
}

func (u *NotificationUsecase) MarkAsRead(ctx context.Context, userID, id uint) error {
	return u.notifRepo.MarkAsRead(ctx, id, userID)
}

func (u *NotificationUsecase) MarkAllAsRead(ctx context.Context, userID uint) error {
	return u.notifRepo.MarkAllAsRead(ctx, userID)
}

func (u *NotificationUsecase) Delete(ctx context.Context, userID, id uint) error {
	return u.notifRepo.Delete(ctx, id, userID)
}