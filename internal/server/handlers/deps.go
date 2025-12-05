package handlers

import (
	"example/job-queue/internal/config"
	"example/job-queue/internal/job"

	"go.uber.org/zap"
)

type HandlerDeps interface {
	GetConfig() *config.Config
	GetStore() *job.JobStore
	GetQueue() *job.JobQueue
	GetLogger() *zap.Logger
}
