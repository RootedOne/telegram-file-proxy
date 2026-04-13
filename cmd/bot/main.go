package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"telegram-file-proxy/internal/access"
	"telegram-file-proxy/internal/config"
	"telegram-file-proxy/internal/file"
	"telegram-file-proxy/internal/ratelimit"
	"telegram-file-proxy/internal/s3"
	"telegram-file-proxy/internal/telegram"
	"telegram-file-proxy/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	err = logger.Init(cfg.LogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Info("Starting Telegram File Proxy Bot",
		zap.String("version", "1.0.0"),
		zap.Int("workers", cfg.WorkerCount),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize S3 client
	s3Client, err := s3.New(ctx, &s3.Config{
		Bucket:          cfg.S3Bucket,
		Region:          cfg.S3Region,
		AccessKey:       cfg.S3AccessKey,
		SecretKey:       cfg.S3SecretKey,
		Endpoint:        cfg.S3Endpoint,
		SignedURLExpiry: cfg.LinkExpireTime,
	})
	if err != nil {
		logger.Error("Failed to initialize S3 client", zap.Error(err))
		os.Exit(1)
	}

	// Initialize file manager
	fileMgr, err := file.New(s3Client, cfg.DownloadDir, cfg.MaxFileSize, cfg.LinkExpireTime)
	if err != nil {
		logger.Error("Failed to initialize file manager", zap.Error(err))
		os.Exit(1)
	}
	defer fileMgr.Stop()

	// Initialize Telegram client
	tgClient, err := telegram.New(cfg.TelegramToken, cfg.TelegramAPIURL)
	if err != nil {
		logger.Error("Failed to initialize Telegram client", zap.Error(err))
		os.Exit(1)
	}
	defer tgClient.Close()

	// Initialize access control
	accessControl := access.New(cfg.AllowedUserIDs)
	logger.Info("Access control initialized",
		zap.Int("allowed_users", len(cfg.AllowedUserIDs)),
	)

	// Initialize rate limiter
	rateLimiter := ratelimit.New(cfg.RateLimitPerSecond, cfg.RateLimitPerMinute)
	logger.Info("Rate limiter initialized",
		zap.Int("per_second", cfg.RateLimitPerSecond),
		zap.Int("per_minute", cfg.RateLimitPerMinute),
	)

	// Create bot handler
	botHandler := NewBotHandler(
		tgClient,
		s3Client,
		fileMgr,
		accessControl,
		rateLimiter,
		cfg.WorkerCount,
	)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start bot
	go botHandler.Start(ctx)

	logger.Info("Bot started and listening for messages")

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Shutdown signal received")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	botHandler.Stop(shutdownCtx)

	logger.Info("Bot stopped gracefully")
}
