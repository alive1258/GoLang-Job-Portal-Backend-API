package domain

import (
	"time"

	"gorm.io/gorm"
)

type CandidateProfile struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	UserID          uint           `gorm:"uniqueIndex;not null" json:"user_id"`
	Headline        string         `gorm:"size:255" json:"headline"`
	Bio             string         `gorm:"type:text" json:"bio"`
	Location        string         `gorm:"size:255" json:"location"`
	ExperienceYears int            `gorm:"default:0" json:"experience_years"`
	ExpectedSalary  float64        `gorm:"default:0" json:"expected_salary"`
	ProfilePicture  string         `gorm:"size:500" json:"profile_picture"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	User        User               `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Skills      []CandidateSkill   `gorm:"foreignKey:CandidateID" json:"skills,omitempty"`
	Educations  []Education        `gorm:"foreignKey:CandidateID" json:"educations,omitempty"`
	Experiences []Experience       `gorm:"foreignKey:CandidateID" json:"experiences,omitempty"`
	Resumes     []Resume           `gorm:"foreignKey:CandidateID" json:"resumes,omitempty"`
}