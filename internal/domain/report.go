package domain

import "time"

type ReportStatus string

const (
	ReportStatusPending  ReportStatus = "pending"
	ReportStatusResolved ReportStatus = "resolved"
	ReportStatusDismissed ReportStatus = "dismissed"
)

type Report struct {
	ID         uint         `gorm:"primaryKey" json:"id"`
	ReporterID uint         `gorm:"not null" json:"reporter_id"`
	TargetType string       `gorm:"size:50;not null" json:"target_type"`
	TargetID   uint         `gorm:"not null" json:"target_id"`
	Reason     string       `gorm:"type:text" json:"reason"`
	Status     ReportStatus `gorm:"size:50;default:pending" json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}