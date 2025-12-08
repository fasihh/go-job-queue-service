package handlers

import (
	"example/job-queue/internal/config"
	"example/job-queue/internal/queue"
	"example/job-queue/internal/store"
)

type HandlerDeps interface {
	GetConfig() *config.Config
	GetStore() *store.JobStore
	GetQueue() *queue.JobQueue
}
