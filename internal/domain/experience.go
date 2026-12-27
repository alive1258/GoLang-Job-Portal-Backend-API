package domain

import "time"

type Experience struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	CandidateID    uint       `gorm:"not null;index" json:"candidate_id"`
	CompanyName    string     `gorm:"size:255;not null" json:"company_name"`
	Position       string     `gorm:"size:255;not null" json:"position"`
	EmploymentType EmploymentType `gorm:"size:50" json:"employment_type"`
	StartDate      time.Time  `json:"start_date"`
	EndDate        *time.Time `json:"end_date"`
	Description    string     `gorm:"type:text" json:"description"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}