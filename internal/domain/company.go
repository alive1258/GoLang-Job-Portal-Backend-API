package domain

import (
	"time"

	"gorm.io/gorm"
)

type VerificationStatus string

const (
	VerificationPending  VerificationStatus = "pending"
	VerificationVerified VerificationStatus = "verified"
	VerificationRejected VerificationStatus = "rejected"
)

type Company struct {
	ID                 uint               `gorm:"primaryKey" json:"id"`
	OwnerID            uint               `gorm:"not null" json:"owner_id"`
	Name               string             `gorm:"size:255;not null" json:"name"`
	Slug               string             `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	Description        string             `gorm:"type:text" json:"description"`
	Industry           string             `gorm:"size:255" json:"industry"`
	CompanySize        string             `gorm:"size:100" json:"company_size"`
	Website            string             `gorm:"size:500" json:"website"`
	Logo               string             `gorm:"size:500" json:"logo"`
	Location           string             `gorm:"size:255" json:"location"`
	VerificationStatus VerificationStatus `gorm:"size:50;default:pending" json:"verification_status"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
	DeletedAt          gorm.DeletedAt     `gorm:"index" json:"-"`

	Owner    User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	Jobs     []Job     `gorm:"foreignKey:CompanyID" json:"jobs,omitempty"`
	Reviews  []CompanyReview `gorm:"foreignKey:CompanyID" json:"reviews,omitempty"`
}