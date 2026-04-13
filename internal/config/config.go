package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	// Telegram
	TelegramToken  string
	TelegramAPIURL string

	// S3
	S3Bucket    string
	S3Region    string
	S3AccessKey string
	S3SecretKey string
	S3Endpoint  string // Optional, for custom S3 endpoints

	// File management
	DownloadDir         string
	MaxFileSize         int64         // in bytes
	LinkExpireTime      time.Duration // default 12 hours
	RotationCleanupTime time.Duration // default 24 hours

	// Access control
	AllowedUserIDs []int64

	// Rate limiting
	RateLimitPerSecond int
	RateLimitPerMinute int

	// Bot settings
	WorkerCount int

	// Logging
	LogLevel string
}

func Load() (*Config, error) {
	cfg := &Config{}

	// Telegram
	cfg.TelegramToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	if cfg.TelegramToken == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}
	cfg.TelegramAPIURL = getEnvOrDefault("TELEGRAM_API_URL", "")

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
	cfg.DownloadDir = getEnvOrDefault("DOWNLOAD_DIR", "/tmp/telegram-downloads")
	cfg.MaxFileSize = getEnvAsInt64("MAX_FILE_SIZE", 100*1024*1024) // 100MB default
	cfg.LinkExpireTime = getEnvAsDuration("LINK_EXPIRE_TIME", 12*time.Hour)
	cfg.RotationCleanupTime = getEnvAsDuration("ROTATION_CLEANUP_TIME", 24*time.Hour)

	// Access control
	allowedUsersStr := os.Getenv("ALLOWED_USER_IDS")
	if allowedUsersStr == "" {
		return nil, fmt.Errorf("ALLOWED_USER_IDS is required (comma-separated list)")
	}

	cfg.AllowedUserIDs = parseUserIDs(allowedUsersStr)
	if len(cfg.AllowedUserIDs) == 0 {
		return nil, fmt.Errorf("ALLOWED_USER_IDS must contain at least one valid user ID")
	}

	// Rate limiting
	cfg.RateLimitPerSecond = getEnvAsInt("RATE_LIMIT_PER_SECOND", 2)
	cfg.RateLimitPerMinute = getEnvAsInt("RATE_LIMIT_PER_MINUTE", 120)

	// Bot settings
	cfg.WorkerCount = getEnvAsInt("WORKER_COUNT", 10)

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

func parseUserIDs(input string) []int64 {
	var userIDs []int64
	parts := strings.Split(input, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if userID, err := strconv.ParseInt(part, 10, 64); err == nil {
			userIDs = append(userIDs, userID)
		}
	}
	return userIDs
}
