package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"telegram-file-proxy/internal/api"
	"telegram-file-proxy/internal/config"
	"telegram-file-proxy/internal/file"
	"telegram-file-proxy/internal/s3"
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

	logger.Info("Starting S3 File Proxy API",
		zap.String("version", "1.0.0"),
		zap.String("port", cfg.Port),
	)

	ctx := context.Background()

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

	// Create and start API server
	server := api.NewServer(cfg, fileMgr)

	go func() {
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed", zap.Error(err))
			os.Exit(1)
		}
	}()

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Shutdown signal received")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Stop(shutdownCtx); err != nil {
		logger.Error("Server shutdown failed", zap.Error(err))
	} else {
		logger.Info("Server stopped gracefully")
	}
}
