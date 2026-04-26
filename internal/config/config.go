package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	// API Configuration
	APIKey string
	Port   string

	// S3
	S3Bucket    string
	S3Region    string
	S3AccessKey string
	S3SecretKey string
	S3Endpoint  string // Optional, for custom S3 endpoints

	// File management
	DownloadDir         string
	MaxFileSize         int64         // in bytes
	LinkExpireTime      time.Duration // default 30 minutes
	RotationCleanupTime time.Duration // default 24 hours

	// Logging
	LogLevel string
}

func Load() (*Config, error) {
	cfg := &Config{}

	// API Configuration
	cfg.APIKey = os.Getenv("API_KEY")
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API_KEY is required")
	}
	cfg.Port = getEnvOrDefault("PORT", "8080")

	// S3
	cfg.S3Bucket = os.Getenv("S3_BUCKET")
	if cfg.S3Bucket == "" {
		return nil, fmt.Errorf("S3_BUCKET is required")
	}

	cfg.S3Region = getEnvOrDefault("S3_REGION", "us-east-1")
	cfg.S3AccessKey = os.Getenv("S3_ACCESS_KEY")
	cfg.S3SecretKey = os.Getenv("S3_SECRET_KEY")
	cfg.S3Endpoint = getEnvOrDefault("S3_ENDPOINT", "")

	// File management
	cfg.DownloadDir = getEnvOrDefault("DOWNLOAD_DIR", "/tmp/api-downloads")
	cfg.MaxFileSize = getEnvAsInt64("MAX_FILE_SIZE", 100*1024*1024) // 100MB default
	cfg.LinkExpireTime = getEnvAsDuration("LINK_EXPIRE_TIME", 30*time.Minute)
	cfg.RotationCleanupTime = getEnvAsDuration("ROTATION_CLEANUP_TIME", 1*time.Minute)

	// Logging
	cfg.LogLevel = getEnvOrDefault("LOG_LEVEL", "info")

	return cfg, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

