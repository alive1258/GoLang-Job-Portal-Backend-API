package domain

import (
	"time"

	"gorm.io/gorm"
)

type ApplicationStatus string

const (
	AppStatusApplied           ApplicationStatus = "applied"
	AppStatusUnderReview       ApplicationStatus = "under_review"
	AppStatusShortlisted       ApplicationStatus = "shortlisted"
	AppStatusInterviewScheduled ApplicationStatus = "interview_scheduled"
	AppStatusInterviewed       ApplicationStatus = "interviewed"
	AppStatusOffered           ApplicationStatus = "offered"
	AppStatusHired             ApplicationStatus = "hired"
	AppStatusRejected          ApplicationStatus = "rejected"
	AppStatusWithdrawn         ApplicationStatus = "withdrawn"
)

type Application struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	JobID       uint              `gorm:"not null;index" json:"job_id"`
	CandidateID uint              `gorm:"not null;index" json:"candidate_id"`
	ResumeID    uint              `gorm:"not null" json:"resume_id"`
	CoverLetter string            `gorm:"type:text" json:"cover_letter"`
	Status      ApplicationStatus `gorm:"size:50;default:applied" json:"status"`
	AppliedAt   time.Time         `json:"applied_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DeletedAt   gorm.DeletedAt    `gorm:"index" json:"-"`

	Job        Job             `gorm:"foreignKey:JobID" json:"job,omitempty"`
	Candidate  CandidateProfile `gorm:"foreignKey:CandidateID" json:"candidate,omitempty"`
	Resume     Resume          `gorm:"foreignKey:ResumeID" json:"resume,omitempty"`
	Interviews []Interview     `gorm:"foreignKey:ApplicationID" json:"interviews,omitempty"`
}