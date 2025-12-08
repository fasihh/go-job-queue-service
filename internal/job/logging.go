package job

import (
	"example/job-queue/internal/logger"
	"fmt"

	"go.uber.org/zap"
)

func LogJobCreated(j *Job) {
	logger.Logger.Info("Job created",
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("max_attempts", j.MaxAttempts),
		zap.String("status", string(j.Status)),
	)
}

func LogJobProcessing(workerId uint, j *Job) {
	logger.Logger.Info(fmt.Sprintf("Job processing by worker %v", workerId),
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
	)
}

func LogJobCompleted(workerId uint, j *Job) {
	logger.Logger.Info(fmt.Sprintf("Job completed by worker %v", workerId),
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("attempts", j.AttemptsMade),
	)
}

func LogJobFailed(workerId uint, j *Job) {
	logger.Logger.Error(fmt.Sprintf("Job failed by worker %v", workerId),
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("attempts", j.AttemptsMade),
		zap.Uint("max_attempts", j.MaxAttempts),
		zap.String("error", j.LastError),
	)
}

func LogJobRetry(workerId uint, j *Job) {
	logger.Logger.Warn(fmt.Sprintf("Job retrying by worker %v", workerId),
		zap.String("id", string(j.ID)),
		zap.String("type", string(j.Type)),
		zap.Uint("attempts", j.AttemptsMade),
		zap.Uint("max_attempts", j.MaxAttempts),
		zap.String("error", j.LastError),
	)
}
