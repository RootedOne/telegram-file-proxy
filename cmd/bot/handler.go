package main

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"telegram-file-proxy/internal/access"
	"telegram-file-proxy/internal/file"
	"telegram-file-proxy/internal/models"
	"telegram-file-proxy/internal/ratelimit"
	"telegram-file-proxy/internal/s3"
	"telegram-file-proxy/internal/telegram"
	"telegram-file-proxy/pkg/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"go.uber.org/zap"
)

// BotHandler orchestrates all bot operations
type BotHandler struct {
	tgClient      *telegram.Client
	s3Client      *s3.Client
	fileMgr       *file.Manager
	accessControl *access.Controller
	rateLimiter   *ratelimit.Limiter

	// Worker pool
	workerCount int
	taskQueue   chan *Task
	done        chan struct{}
	wg          sync.WaitGroup
}

// Task represents a work item
type Task struct {
	Type   string // "download", "upload", "cleanup", etc.
	UserID int64
	Update *tgbotapi.Update
	Data   map[string]interface{}
}

// NewBotHandler creates a new bot handler
func NewBotHandler(
	tgClient *telegram.Client,
	s3Client *s3.Client,
	fileMgr *file.Manager,
	accessControl *access.Controller,
	rateLimiter *ratelimit.Limiter,
	workerCount int,
) *BotHandler {
	return &BotHandler{
		tgClient:      tgClient,
		s3Client:      s3Client,
		fileMgr:       fileMgr,
		accessControl: accessControl,
		rateLimiter:   rateLimiter,
		workerCount:   workerCount,
		taskQueue:     make(chan *Task, workerCount*10),
		done:          make(chan struct{}),
	}
}

// Start starts the bot handler
func (bh *BotHandler) Start(ctx context.Context) {
	// Start worker pool
	for i := 0; i < bh.workerCount; i++ {
		bh.wg.Add(1)
		go bh.worker(ctx, i)
	}

	logger.Info("Worker pool started", zap.Int("workers", bh.workerCount))

	// Start listening for Telegram updates
	bh.wg.Add(1)
	go bh.handleUpdates(ctx)
}

// Stop gracefully stops the bot handler
func (bh *BotHandler) Stop(ctx context.Context) {
	close(bh.done)

	// Wait for workers to finish or context deadline
	done := make(chan struct{})
	go func() {
		bh.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		logger.Info("All workers stopped")
	case <-ctx.Done():
		logger.Warn("Shutdown timeout, forcing stop")
	}
}

// worker processes tasks from the queue
func (bh *BotHandler) worker(ctx context.Context, workerID int) {
	defer bh.wg.Done()

	logger.Debug("Worker started", zap.Int("worker_id", workerID))

	for {
		select {
		case <-bh.done:
			logger.Debug("Worker stopped", zap.Int("worker_id", workerID))
			return

		case task := <-bh.taskQueue:
			if task == nil {
				return
			}

			bh.processTask(ctx, task, workerID)
		}
	}
}

// processTask processes a single task
func (bh *BotHandler) processTask(ctx context.Context, task *Task, workerID int) {
	logger.Debug("Processing task",
		zap.String("type", task.Type),
		zap.Int64("user_id", task.UserID),
		zap.Int("worker_id", workerID),
	)

	switch task.Type {
	case "handle_file":
		bh.handleFileUpload(ctx, task)
	case "send_message":
		bh.sendMessage(ctx, task)
	default:
		logger.Warn("Unknown task type", zap.String("type", task.Type))
	}
}

// handleUpdates receives updates from Telegram
func (bh *BotHandler) handleUpdates(ctx context.Context) {
	defer bh.wg.Done()

	updates := bh.tgClient.GetUpdates()

	for {
		select {
		case <-bh.done:
			return

		case update := <-updates:
			// Check rate limit
			userID := bh.getUserID(update)
			if userID == 0 {
				continue
			}

			if !bh.rateLimiter.Allow(userID) {
				logger.Warn("Rate limit exceeded", zap.Int64("user_id", userID))
				bh.taskQueue <- &Task{
					Type:   "send_message",
					UserID: userID,
					Data: map[string]interface{}{
						"chat_id": userID,
						"text":    "⚠️ Rate limit exceeded. Please wait before sending more messages.",
					},
				}
				continue
			}

			// Check access control
			if !bh.accessControl.IsAllowed(userID) {
				logger.Warn("Unauthorized user tried to use bot", zap.Int64("user_id", userID))
				bh.taskQueue <- &Task{
					Type:   "send_message",
					UserID: userID,
					Data: map[string]interface{}{
						"chat_id": userID,
						"text":    "❌ You are not authorized to use this bot.",
					},
				}
				continue
			}

			// Route update
			if update.Message != nil {
				bh.routeMessage(ctx, userID, update)
			}
		}
	}
}

// routeMessage routes a message to the appropriate handler
func (bh *BotHandler) routeMessage(ctx context.Context, userID int64, update tgbotapi.Update) {
	msg := update.Message

	if msg.Text != "" {
		// Handle text commands
		if msg.Text == "/start" {
			bh.taskQueue <- &Task{
				Type:   "send_message",
				UserID: userID,
				Data: map[string]interface{}{
					"chat_id": msg.Chat.ID,
					"text":    "👋 Welcome! Send me a file download link and I'll upload it to our secure storage.",
				},
			}
		} else if msg.Text == "/help" {
			helpText := "📖 *How to use this bot:*\n\n" +
				"1. Send me a file download link\n" +
				"2. I'll download and upload it to secure storage\n" +
				"3. You'll get a download link valid for 12 hours\n\n" +
				"*Supported:* Files up to 100MB"
			bh.taskQueue <- &Task{
				Type:   "send_message",
				UserID: userID,
				Data: map[string]interface{}{
					"chat_id": msg.Chat.ID,
					"text":    helpText,
				},
			}
		} else {
			// Assume it's a file download link
			bh.taskQueue <- &Task{
				Type:   "handle_file",
				UserID: userID,
				Update: &update,
				Data: map[string]interface{}{
					"url": msg.Text,
				},
			}
		}
	} else if msg.Document != nil {
		// Handle document upload
		bh.taskQueue <- &Task{
			Type:   "handle_file",
			UserID: userID,
			Update: &update,
			Data: map[string]interface{}{
				"file_id":  msg.Document.FileID,
				"filename": msg.Document.FileName,
			},
		}
	}
}

// handleFileUpload handles file download and upload
func (bh *BotHandler) handleFileUpload(ctx context.Context, task *Task) {
	userID := task.UserID
	chatID := task.Update.Message.Chat.ID

	// Send acknowledgment
	bh.tgClient.SendMessage(ctx, chatID, "⏳ Processing your file, please wait...")

	// Generate file ID
	filename := "file"
	if fn, ok := task.Data["filename"].(string); ok {
		filename = fn
	}

	fileID := file.GenerateFileID(userID, filename)
	s3Key := file.GenerateS3Key(userID, filename, fileID)

	// Create file data model
	fileData := &models.FileData{
		ID:         fileID,
		UserID:     userID,
		S3Key:      s3Key,
		S3Bucket:   bh.s3Client.GetBucket(),
		Status:     "downloading",
		CreatedAt:  time.Now(),
		Filename:   filename,
		MessageID:  task.Update.Message.MessageID,
		MaxRetries: 3,
	}

	// Determine source and download
	var localPath string
	var downloadErr error

	if tgFileID, ok := task.Data["file_id"].(string); ok {
		// Download from Telegram
		localPath = filepath.Join(bh.fileMgr.GetDownloadDir(), fileID)
		downloadErr = bh.tgClient.DownloadFile(ctx, tgFileID, localPath)
		fileData.TelegramFileID = tgFileID
	} else if url, ok := task.Data["url"].(string); ok {
		// Download from URL
		localPath = filepath.Join(bh.fileMgr.GetDownloadDir(), fileID)
		downloadErr = downloadFromURL(ctx, url, localPath)
	}

	if downloadErr != nil {
		logger.Error("Failed to download file",
			zap.String("file_id", fileID),
			zap.Error(downloadErr),
		)
		fileData.SetStatus("failed")
		fileData.LastError = downloadErr.Error()

		bh.tgClient.SendMessage(ctx, chatID,
			fmt.Sprintf("❌ Failed to process file: %v", downloadErr))
		return
	}

	fileData.LocalPath = localPath
	fileData.SetStatus("uploading")
	bh.fileMgr.SaveFile(fileData)

	// Upload to S3
	signedURL, err := bh.fileMgr.UploadFileToS3(ctx, fileData)
	if err != nil {
		logger.Error("Failed to upload file to S3",
			zap.String("file_id", fileID),
			zap.Error(err),
		)
		fileData.SetStatus("failed")
		bh.tgClient.SendMessage(ctx, chatID,
			fmt.Sprintf("❌ Failed to upload file: %v", err))
		return
	}

	// Delete local file
	if err := bh.fileMgr.DeleteLocalFile(localPath); err != nil {
		logger.Warn("Failed to delete local file",
			zap.String("file_id", fileID),
			zap.Error(err),
		)
	}

	// Send success message with download link
	successMsg := fmt.Sprintf(
		"✅ File uploaded successfully!\n\n"+
			"📥 [Download File](%s)\n\n"+
			"⏰ Link expires in 12 hours\n"+
			"📦 File size: %.2f MB",
		signedURL,
		float64(fileData.Size)/(1024*1024),
	)

	bh.tgClient.SendMessageWithFile(ctx, chatID, successMsg, signedURL)

	logger.Info("File processed successfully",
		zap.String("file_id", fileID),
		zap.Int64("user_id", userID),
		zap.Int64("size", fileData.Size),
	)
}

// sendMessage sends a message task
func (bh *BotHandler) sendMessage(ctx context.Context, task *Task) {
	chatID := task.Data["chat_id"].(int64)
	text := task.Data["text"].(string)

	_, err := bh.tgClient.SendMessage(ctx, chatID, text)
	if err != nil {
		logger.Error("Failed to send message",
			zap.Int64("chat_id", chatID),
			zap.Error(err),
		)
	}
}

// getUserID extracts user ID from update
func (bh *BotHandler) getUserID(update tgbotapi.Update) int64 {
	if update.Message != nil && update.Message.From != nil {
		return update.Message.From.ID
	}
	return 0
}
