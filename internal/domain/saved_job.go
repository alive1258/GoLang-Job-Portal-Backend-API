package domain

import "time"

type SavedJob struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CandidateID uint      `gorm:"not null;index;uniqueIndex:idx_candidate_job" json:"candidate_id"`
	JobID       uint      `gorm:"not null;index;uniqueIndex:idx_candidate_job" json:"job_id"`
	CreatedAt   time.Time `json:"created_at"`

	Job Job `gorm:"foreignKey:JobID" json:"job,omitempty"`
}