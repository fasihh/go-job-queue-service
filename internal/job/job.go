package job

import (
	"time"

	"example/job-queue/internal/config"

	"github.com/segmentio/ksuid"
)

type UUID string
type JobStatus string

const (
	Pending    JobStatus = "pending"
	Processing JobStatus = "processing"
	Failed     JobStatus = "failed"
	Completed  JobStatus = "completed"
)

type Job struct {
	ID           UUID       `json:"id"`
	AttemptsMade uint       `json:"attempts_made"`
	MaxAttempts  uint       `json:"max_attempts"`
	Payload      [4]float32 `json:"payload"`
	Result       *string    `json:"result"`
	Status       JobStatus  `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastError    string     `json:"last_error,omitempty"`
}

func NewJobWithMaxAttempts(payload [4]float32, maxAttempts uint) *Job {
	now := time.Now()
	return &Job{
		ID:           UUID(ksuid.New().String()),
		AttemptsMade: 0,
		MaxAttempts:  maxAttempts,
		Payload:      payload,
		Status:       Pending,
		UpdatedAt:    now,
		CreatedAt:    now,
	}
}

func NewJob(payload [4]float32, cfg *config.Config) *Job {
	return NewJobWithMaxAttempts(payload, cfg.MaxAttempts)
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

func (j *Job) MarkCompleted(result string) {
	j.Status = Completed
	j.LastError = ""
	j.Result = &result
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
