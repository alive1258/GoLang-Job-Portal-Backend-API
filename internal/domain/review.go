package domain

import "time"

type CompanyReview struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CompanyID   uint      `gorm:"not null;index" json:"company_id"`
	CandidateID uint      `gorm:"not null;index" json:"candidate_id"`
	Rating      int       `gorm:"not null" json:"rating"`
	Review      string    `gorm:"type:text" json:"review"`
	CreatedAt   time.Time `json:"created_at"`

	Company Company `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
}