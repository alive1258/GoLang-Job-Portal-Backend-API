package domain

import "time"

type Education struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	CandidateID   uint      `gorm:"not null;index" json:"candidate_id"`
	Institution   string    `gorm:"size:255;not null" json:"institution"`
	Degree        string    `gorm:"size:255" json:"degree"`
	FieldOfStudy  string    `gorm:"size:255" json:"field_of_study"`
	StartDate     time.Time `json:"start_date"`
	EndDate       *time.Time `json:"end_date"`
	Description   string    `gorm:"type:text" json:"description"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}