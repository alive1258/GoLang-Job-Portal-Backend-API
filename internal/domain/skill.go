package domain

import (
	"time"

	"gorm.io/gorm"
)

type Skill struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:255;uniqueIndex;not null" json:"name"`
	Slug      string         `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type CandidateSkill struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	CandidateID      uint      `gorm:"not null;index" json:"candidate_id"`
	SkillID          uint      `gorm:"not null;index" json:"skill_id"`
	ProficiencyLevel string    `gorm:"size:50" json:"proficiency_level"`
	CreatedAt        time.Time `json:"created_at"`

	Skill Skill `gorm:"foreignKey:SkillID" json:"skill,omitempty"`
}

type JobSkill struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	JobID     uint      `gorm:"not null;index" json:"job_id"`
	SkillID   uint      `gorm:"not null;index" json:"skill_id"`
	CreatedAt time.Time `json:"created_at"`

	Skill Skill `gorm:"foreignKey:SkillID" json:"skill,omitempty"`
}