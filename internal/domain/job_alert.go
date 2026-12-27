package domain

import "time"

type JobAlert struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	CandidateID    uint      `gorm:"not null;index" json:"candidate_id"`
	Keyword        string    `gorm:"size:255" json:"keyword"`
	Location       string    `gorm:"size:255" json:"location"`
	EmploymentType string    `gorm:"size:50" json:"employment_type"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}