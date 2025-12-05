package job

import (
	"testing"
	"time"

	"example/job-queue/internal/config"
)

func TestNewJobWithMaxAttempts(t *testing.T) {
	jobType := JobType("email")
	maxAttempts := uint(3)

	j := NewJobWithMaxAttempts(jobType, maxAttempts)

	if j.ID == "" {
		t.Error("job ID should not be empty")
	}
	if j.Type != jobType {
		t.Errorf("Type = %v, want %v", j.Type, jobType)
	}
	if j.MaxAttempts != maxAttempts {
		t.Errorf("MaxAttempts = %d, want %d", j.MaxAttempts, maxAttempts)
	}
	if j.AttemptsMade != 0 {
		t.Errorf("AttemptsMade = %d, want 0", j.AttemptsMade)
	}
	if j.Status != Pending {
		t.Errorf("Status = %v, want %v", j.Status, Pending)
	}
	if j.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestNewJob(t *testing.T) {
	cfg := &config.Config{
		WorkerCount:    2,
		MaxAttempts:    5,
		TimeoutSeconds: 60,
	}
	jobType := JobType("email")

	j := NewJob(jobType, cfg)

	if j.ID == "" {
		t.Error("job ID should not be empty")
	}
	if j.Type != jobType {
		t.Errorf("Type = %v, want %v", j.Type, jobType)
	}
	if j.MaxAttempts != cfg.MaxAttempts {
		t.Errorf("MaxAttempts = %d, want %d", j.MaxAttempts, cfg.MaxAttempts)
	}
	if j.Status != Pending {
		t.Errorf("Status = %v, want %v", j.Status, Pending)
	}
}

func TestJobStatusConstants(t *testing.T) {
	tests := []struct {
		name   string
		status JobStatus
	}{
		{"pending", Pending},
		{"processing", Processing},
		{"failed", Failed},
		{"completed", Completed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.status == "" {
				t.Errorf("JobStatus %s should not be empty", tt.name)
			}
		})
	}
}

func TestJobIDUniqueness(t *testing.T) {
	j1 := NewJobWithMaxAttempts("email", 3)
	j2 := NewJobWithMaxAttempts("image", 3)

	if j1.ID == j2.ID {
		t.Error("two jobs should have different IDs")
	}
}

func TestJobTimestamp(t *testing.T) {
	beforeCreate := time.Now()
	j := NewJobWithMaxAttempts("email", 3)
	afterCreate := time.Now()

	if j.CreatedAt.Before(beforeCreate) || j.CreatedAt.After(afterCreate) {
		t.Error("CreatedAt should be between beforeCreate and afterCreate")
	}
}

func TestJobDefaultValues(t *testing.T) {
	j := NewJobWithMaxAttempts("image", 2)

	if j.AttemptsMade != 0 {
		t.Errorf("AttemptsMade should default to 0, got %d", j.AttemptsMade)
	}
	if j.Status != Pending {
		t.Errorf("Status should default to Pending, got %v", j.Status)
	}
}

func TestNewJobWithDifferentConfigs(t *testing.T) {
	configs := []struct {
		name        string
		maxAttempts uint
	}{
		{"low attempts", 1},
		{"medium attempts", 5},
		{"high attempts", 10},
	}

	for _, cfg := range configs {
		t.Run(cfg.name, func(t *testing.T) {
			config := &config.Config{
				WorkerCount:    2,
				MaxAttempts:    cfg.maxAttempts,
				TimeoutSeconds: 60,
			}
			j := NewJob("email", config)
			if j.MaxAttempts != cfg.maxAttempts {
				t.Errorf("MaxAttempts = %d, want %d", j.MaxAttempts, cfg.maxAttempts)
			}
		})
	}
}
