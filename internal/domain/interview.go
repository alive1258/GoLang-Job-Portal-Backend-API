package domain

import "time"

type InterviewStatus string

const (
	InterviewStatusScheduled InterviewStatus = "scheduled"
	InterviewStatusCompleted InterviewStatus = "completed"
	InterviewStatusCancelled InterviewStatus = "cancelled"
	InterviewStatusRescheduled InterviewStatus = "rescheduled"
)

type InterviewType string

const (
	InterviewTypePhone InterviewType = "phone"
	InterviewTypeVideo InterviewType = "video"
	InterviewTypeOnsite InterviewType = "on_site"
)

type Interview struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	ApplicationID   uint            `gorm:"not null;index" json:"application_id"`
	InterviewType   InterviewType   `gorm:"size:50" json:"interview_type"`
	ScheduledAt     time.Time       `json:"scheduled_at"`
	LocationOrLink  string          `gorm:"size:500" json:"location_or_link"`
	Status          InterviewStatus `gorm:"size:50;default:scheduled" json:"status"`
	Feedback        string          `gorm:"type:text" json:"feedback"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}