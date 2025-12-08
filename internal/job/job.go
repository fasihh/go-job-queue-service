package job

import (
	"time"

	"example/job-queue/internal/config"

	"github.com/segmentio/ksuid"
)

type UUID string
type JobStatus string
type JobType string

const (
	Pending    JobStatus = "pending"
	Processing JobStatus = "processing"
	Failed     JobStatus = "failed"
	Completed  JobStatus = "completed"
)

const (
	Email JobType = "email"
	Image JobType = "image"
)

type Job struct {
	ID           UUID      `json:"id"`
	Type         JobType   `json:"type"`
	AttemptsMade uint      `json:"attempts_made"`
	MaxAttempts  uint      `json:"max_attempts"`
	Status       JobStatus `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastError    string    `json:"last_error,omitempty"`
}

func NewJobWithMaxAttempts(jobType JobType, maxAttempts uint) *Job {
	now := time.Now()
	return &Job{
		ID:           UUID(ksuid.New().String()),
		Type:         jobType,
		AttemptsMade: 0,
		MaxAttempts:  maxAttempts,
		Status:       Pending,
		UpdatedAt:    now,
		CreatedAt:    now,
	}
}

func NewJob(jobType JobType, cfg *config.Config) *Job {
	return NewJobWithMaxAttempts(jobType, cfg.MaxAttempts)
}

func IsValidJobType(jobType JobType) bool {
	return map[JobType]bool{Email: true, Image: true}[jobType]
}

func IsValidJobStatus(jobStatus JobStatus) bool {
	return map[JobStatus]bool{Completed: true, Pending: true, Failed: true, Processing: true}[jobStatus]
}

func (j *Job) MarkPending() {
	j.Status = Pending
	j.UpdatedAt = time.Now()
}

func (j *Job) MarkProcessing() {
	j.Status = Processing
	j.UpdatedAt = time.Now()
}

func (j *Job) MarkCompleted() {
	j.Status = Completed
	j.LastError = ""
	j.UpdatedAt = time.Now()
}

func (j *Job) MarkFailed(err error) {
	j.Status = Failed
	if err != nil {
		j.LastError = err.Error()
	}
	j.UpdatedAt = time.Now()
}

func (j *Job) MarkRetry(err error) {
	j.AttemptsMade++
	if err != nil {
		j.LastError = err.Error()
	}
	j.Status = Pending
	j.UpdatedAt = time.Now()
}
