package config

import (
	"os"
	"testing"
)

func TestReadConfig(t *testing.T) {
	tests := []struct {
		name      string
		wantErr   bool
		checkFunc func(t *testing.T, cfg *Config)
	}{
		{
			name:    "successfully read config",
			wantErr: false,
			checkFunc: func(t *testing.T, cfg *Config) {
				if cfg == nil {
					t.Fatalf("config should not be nil")
				}
				if cfg.MaxAttempts == 0 {
					t.Error("MaxAttempts should not be 0")
				}
				if cfg.WorkerCount == 0 {
					t.Error("WorkerCount should not be 0")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := ReadConfig()
			if (err != nil) != tt.wantErr {
				t.Errorf("ReadConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.checkFunc != nil {
				tt.checkFunc(t, cfg)
			}
		})
	}
}

func TestConfigStruct(t *testing.T) {
	cfg := &Config{
		WorkerCount:    5,
		MaxAttempts:    10,
		TimeoutSeconds: 120,
	}

	if cfg.WorkerCount != 5 {
		t.Errorf("WorkerCount = %d, want 5", cfg.WorkerCount)
	}
	if cfg.MaxAttempts != 10 {
		t.Errorf("MaxAttempts = %d, want 10", cfg.MaxAttempts)
	}
	if cfg.TimeoutSeconds != 120 {
		t.Errorf("TimeoutSeconds = %d, want 120", cfg.TimeoutSeconds)
	}
}

func TestConfigFileNotFound(t *testing.T) {
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}

	cfg, err := ReadConfig()
	if err == nil {
		t.Error("expected error when config file doesn't exist, got nil")
	}
	if cfg != nil {
		t.Error("config should be nil when file doesn't exist")
	}
}

func TestConfigPath(t *testing.T) {
	configPath := "../../config.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Skipf("config file not found at %s, skipping path test", configPath)
	}
}
