package config

import (
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	WorkerCount    uint `yaml:"worker_count"`
	MaxAttempts    uint `yaml:"max_attempts"`
	TimeoutSeconds uint `yaml:"timeout_seconds"`
	QueueBuffer    uint `yaml:"buffer_size"`
}

func ReadConfig() (*Config, error) {
	var possiblePaths = []string{
		"../../config.yaml",
		"../config.yaml",
		"./config.yaml",
	}

	for _, path := range possiblePaths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		cfg := new(Config)
		err = yaml.Unmarshal(data, cfg)
		if err != nil {
			return nil, err
		}

		return cfg, nil
	}

	return nil, fmt.Errorf("failed to read config from all possible paths")
}
