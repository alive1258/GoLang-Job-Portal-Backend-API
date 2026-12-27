package domain

import (
	"time"

	"gorm.io/gorm"
)

type NotificationType string

const (
	NotificationTypeApplication NotificationType = "application"
	NotificationTypeInterview   NotificationType = "interview"
	NotificationTypeJobAlert    NotificationType = "job_alert"
	NotificationTypeSystem      NotificationType = "system"
)

type Notification struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	UserID    uint             `gorm:"not null;index" json:"user_id"`
	Title     string           `gorm:"size:255" json:"title"`
	Message   string           `gorm:"type:text" json:"message"`
	Type      NotificationType `gorm:"size:50" json:"type"`
	IsRead    bool             `gorm:"default:false" json:"is_read"`
	CreatedAt time.Time        `json:"created_at"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"-"`
}