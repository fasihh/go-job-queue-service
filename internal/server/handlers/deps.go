package handlers

import (
	"example/job-queue/internal/config"
	"example/job-queue/internal/job"
)

type HandlerDeps interface {
	GetConfig() *config.Config
	GetStore() *job.JobStore
	GetQueue() *job.JobQueue
}
