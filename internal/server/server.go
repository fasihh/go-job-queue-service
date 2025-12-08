package server

import (
	"example/job-queue/internal/config"
	"example/job-queue/internal/logger"
	"example/job-queue/internal/queue"
	"example/job-queue/internal/server/handlers"
	"example/job-queue/internal/store"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
)

type Server struct {
	Config *config.Config
	Router *gin.Engine
	Store  *store.JobStore
	Queue  *queue.JobQueue
}

func NewServer(cfg *config.Config) (*Server, error) {
	js, err := store.NewJobStore(os.Getenv("DATA_PATH"))
	if err != nil {
		return nil, err
	}

	jq := queue.NewJobQueue(cfg, js)

	s := &Server{
		Config: cfg,
		Router: gin.Default(),
		Store:  js,
		Queue:  jq,
	}
	s.registerRoutes()
	return s, nil
}

func (s *Server) registerRoutes() {
	s.Router.POST("jobs", handlers.CreateJob(s))
	s.Router.GET("jobs", handlers.GetAllJobs(s))
	s.Router.GET("jobs/:id", handlers.GetJobByID(s))
}

func (s *Server) Start(port string) error {
	address := fmt.Sprintf("localhost:%v", port)
	err := s.Queue.Start()
	if err != nil {
		return err
	}
	return s.Router.Run(address)
}

func (s *Server) Shutdown() {
	logger.Logger.Info("Stopping job queue workers...")
	s.Queue.Shutdown()
	s.Store.Close()
	logger.Logger.Info("Job queue shutdown complete")
}

func (s *Server) GetConfig() *config.Config {
	return s.Config
}

func (s *Server) GetStore() *store.JobStore {
	return s.Store
}

func (s *Server) GetQueue() *queue.JobQueue {
	return s.Queue
}
