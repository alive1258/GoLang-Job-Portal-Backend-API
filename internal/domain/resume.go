package domain

import (
	"time"

	"gorm.io/gorm"
)

type Resume struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	CandidateID      uint           `gorm:"not null;index" json:"candidate_id"`
	FileURL          string         `gorm:"size:500;not null" json:"file_url"`
	OriginalFilename string         `gorm:"size:255" json:"original_filename"`
	IsDefault        bool           `gorm:"default:false" json:"is_default"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	Candidate CandidateProfile `gorm:"foreignKey:CandidateID" json:"candidate,omitempty"`
}