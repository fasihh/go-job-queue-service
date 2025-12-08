package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"example/job-queue/internal/config"
	"example/job-queue/internal/logger"
	"example/job-queue/internal/server"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	log.SetPrefix("job-queue: ")
	log.SetFlags(0)

	if err := logger.Init(); err != nil {
		log.Fatal(err)
	}
	defer logger.Close()

	cfg, err := config.ReadConfig()
	if err != nil {
		log.Fatal(err)
	}

	s, err := server.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if err := s.Start(port); err != nil {
			log.Fatal(err)
		}
	}()

	sig := <-sigChan
	logger.Logger.Info(fmt.Sprintf("Received signal: %v", sig))
	logger.Logger.Info("Shutting down server...")

	s.Shutdown()
	logger.Logger.Info("Server shutdown complete")
}
