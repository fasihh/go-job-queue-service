package server

import (
	"example/job-queue/internal/config"
	"example/job-queue/internal/job"
	"example/job-queue/internal/logger"
	"example/job-queue/internal/server/handlers"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Server struct {
	Config *config.Config
	Router *gin.Engine
	Store  *job.JobStore
	Queue  *job.JobQueue
	Logger *zap.Logger
}

func NewServer(cfg *config.Config) *Server {
	s := &Server{
		Config: cfg,
		Router: gin.Default(),
		Store:  job.NewJobStore(),
		Queue:  job.NewJobQueue(cfg.WorkerCount, cfg.QueueBuffer, logger.Logger),
		Logger: logger.Logger,
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.Router.POST("jobs", handlers.CreateJob(s))
	s.Router.GET("jobs", handlers.GetAllJobs(s))
	s.Router.GET("jobs/:id", handlers.GetJobByID(s))
}

func (s *Server) Start(port string) {
	address := fmt.Sprintf("localhost:%v", port)
	s.Queue.Start()
	s.Router.Run(address)
}

func (s *Server) Shutdown() {
	s.Logger.Info("Stopping job queue workers...")
	s.Queue.Shutdown()
	s.Logger.Info("Job queue shutdown complete")
}

func (s *Server) GetConfig() *config.Config {
	return s.Config
}

func (s *Server) GetStore() *job.JobStore {
	return s.Store
}

func (s *Server) GetQueue() *job.JobQueue {
	return s.Queue
}

func (s *Server) GetLogger() *zap.Logger {
	return s.Logger
}
