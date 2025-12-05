package job

import (
	"go.uber.org/zap"
)

func LogJobCreated(logger *zap.Logger, j *Job) {
	logger.Info("Job created",
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("max_attempts", j.MaxAttempts),
		zap.String("status", string(j.Status)),
	)
}

func LogJobProcessing(logger *zap.Logger, j *Job) {
	logger.Info("Job processing started",
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
	)
}

func LogJobCompleted(logger *zap.Logger, j *Job) {
	logger.Info("Job completed",
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("attempts", j.AttemptsMade),
	)
}

func LogJobFailed(logger *zap.Logger, j *Job) {
	logger.Error("Job failed",
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("attempts", j.AttemptsMade),
		zap.Uint("max_attempts", j.MaxAttempts),
		zap.String("error", j.LastError),
	)
}

func LogJobRetry(logger *zap.Logger, j *Job) {
	logger.Warn("Job retry",
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("attempts", j.AttemptsMade),
		zap.Uint("max_attempts", j.MaxAttempts),
		zap.String("error", j.LastError),
	)
}
