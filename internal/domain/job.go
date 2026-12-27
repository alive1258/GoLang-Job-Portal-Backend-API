package domain

import (
	"time"

	"gorm.io/gorm"
)

type JobStatus string

const (
	JobStatusDraft     JobStatus = "draft"
	JobStatusPublished JobStatus = "published"
	JobStatusClosed    JobStatus = "closed"
	JobStatusExpired   JobStatus = "expired"
)

type EmploymentType string

const (
	EmploymentFullTime   EmploymentType = "full_time"
	EmploymentPartTime   EmploymentType = "part_time"
	EmploymentContract   EmploymentType = "contract"
	EmploymentInternship EmploymentType = "internship"
	EmploymentFreelance  EmploymentType = "freelance"
)

type WorkplaceType string

const (
	WorkplaceOnSite WorkplaceType = "on_site"
	WorkplaceRemote WorkplaceType = "remote"
	WorkplaceHybrid WorkplaceType = "hybrid"
)

type ExperienceLevel string

const (
	ExperienceEntry  ExperienceLevel = "entry"
	ExperienceJunior ExperienceLevel = "junior"
	ExperienceMid    ExperienceLevel = "mid"
	ExperienceSenior ExperienceLevel = "senior"
	ExperienceLead   ExperienceLevel = "lead"
)

type Job struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	CompanyID        uint           `gorm:"not null;index" json:"company_id"`
	Title            string         `gorm:"size:255;not null" json:"title"`
	Slug             string         `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	Description      string         `gorm:"type:text" json:"description"`
	Requirements     string         `gorm:"type:text" json:"requirements"`
	Responsibilities string         `gorm:"type:text" json:"responsibilities"`
	EmploymentType   EmploymentType `gorm:"size:50;not null" json:"employment_type"`
	WorkplaceType    WorkplaceType  `gorm:"size:50;not null" json:"workplace_type"`
	ExperienceLevel  ExperienceLevel `gorm:"size:50;not null" json:"experience_level"`
	SalaryMin        float64        `gorm:"default:0" json:"salary_min"`
	SalaryMax        float64        `gorm:"default:0" json:"salary_max"`
	Location         string         `gorm:"size:255" json:"location"`
	Deadline         *time.Time     `json:"deadline"`
	Status           JobStatus      `gorm:"size:50;default:draft" json:"status"`
	PublishedAt      *time.Time     `json:"published_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	Company      Company      `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	JobSkills    []JobSkill   `gorm:"foreignKey:JobID" json:"skills,omitempty"`
	Applications []Application `gorm:"foreignKey:JobID" json:"applications,omitempty"`
}