package file

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"telegram-file-proxy/internal/models"
	"telegram-file-proxy/internal/s3"
	"telegram-file-proxy/pkg/logger"

	"go.uber.org/zap"
)

// Manager handles file operations
type Manager struct {
	s3Client     *s3.Client
	downloadDir  string
	maxFileSize  int64
	expireTime   time.Duration
	files        map[string]*models.FileData
	mu           sync.RWMutex
	cleanupTick  *time.Ticker
	rotationTick *time.Ticker
	done         chan struct{}
}

// New creates a new file manager
func New(s3Client *s3.Client, downloadDir string, maxFileSize int64, expireTime time.Duration) (*Manager, error) {
	// Create download directory if it doesn't exist
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create download directory: %w", err)
	}

	m := &Manager{
		s3Client:     s3Client,
		downloadDir:  downloadDir,
		maxFileSize:  maxFileSize,
		expireTime:   expireTime,
		files:        make(map[string]*models.FileData),
		cleanupTick:  time.NewTicker(1 * time.Hour),  // cleanup every hour
		rotationTick: time.NewTicker(24 * time.Hour), // rotation daily
		done:         make(chan struct{}),
	}

	// Start background cleanup routine
	go m.backgroundTasks()

	logger.Info("File manager initialized",
		zap.String("download_dir", downloadDir),
		zap.Int64("max_file_size", maxFileSize),
		zap.Duration("expire_time", expireTime),
	)

	return m, nil
}

// backgroundTasks handles cleanup and rotation tasks
func (m *Manager) backgroundTasks() {
	for {
		select {
		case <-m.done:
			return

		case <-m.cleanupTick.C:
			m.cleanupExpiredFiles()

		case <-m.rotationTick.C:
			m.rotateFiles()
		}
	}
}

// SaveFile saves file data to tracking
func (m *Manager) SaveFile(fileData *models.FileData) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.files[fileData.ID] = fileData
	logger.Info("File saved to tracking",
		zap.String("file_id", fileData.ID),
		zap.Int64("user_id", fileData.UserID),
	)
}

// GetFile retrieves file data by ID
func (m *Manager) GetFile(fileID string) (*models.FileData, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	file, exists := m.files[fileID]
	return file, exists
}

// GetUserFiles retrieves all files for a user
func (m *Manager) GetUserFiles(userID int64) []*models.FileData {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var userFiles []*models.FileData
	for _, file := range m.files {
		if file.UserID == userID {
			userFiles = append(userFiles, file)
		}
	}

	return userFiles
}

// UploadFileToS3 uploads a local file to S3 and generates signed URL
func (m *Manager) UploadFileToS3(ctx context.Context, fileData *models.FileData) (string, error) {
	// Verify file exists and check size
	fileInfo, err := os.Stat(fileData.LocalPath)
	if err != nil {
		fileData.LastError = err.Error()
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	if fileInfo.Size() > m.maxFileSize {
		err := fmt.Errorf("file size exceeds maximum allowed: %d > %d", fileInfo.Size(), m.maxFileSize)
		fileData.LastError = err.Error()
		return "", err
	}

	fileData.Size = fileInfo.Size()

	// Upload to S3
	s3Key, err := m.s3Client.UploadFile(ctx, fileData.LocalPath, fileData.S3Key)
	if err != nil {
		fileData.LastError = err.Error()
		return "", err
	}

	fileData.SetStatus("uploaded")
	fileData.S3UploadedAt = time.Now()
	fileData.ExpiresAt = time.Now().Add(m.expireTime)

	// Generate signed URL
	signedURL, err := m.s3Client.GenerateSignedURL(ctx, s3Key)
	if err != nil {
		fileData.LastError = err.Error()
		return "", err
	}

	fileData.S3SignedURL = signedURL

	logger.Info("File uploaded and signed URL generated",
		zap.String("file_id", fileData.ID),
		zap.String("s3_key", s3Key),
		zap.Time("expires_at", fileData.ExpiresAt),
	)

	return signedURL, nil
}

// DeleteLocalFile deletes a local file
func (m *Manager) DeleteLocalFile(filePath string) error {
	if err := os.Remove(filePath); err != nil {
		logger.Warn("Failed to delete local file",
			zap.String("path", filePath),
			zap.Error(err),
		)
		return err
	}

	logger.Info("Local file deleted", zap.String("path", filePath))
	return nil
}

// cleanupExpiredFiles removes expired files from tracking and S3
func (m *Manager) cleanupExpiredFiles() {
	m.mu.Lock()
	defer m.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	now := time.Now()
	filesToDelete := make([]string, 0)

	for fileID, file := range m.files {
		// Delete if older than 72 hours
		if now.Sub(file.CreatedAt) > 72*time.Hour {
			filesToDelete = append(filesToDelete, fileID)

			// Try to delete from S3
			if file.S3Key != "" {
				if err := m.s3Client.DeleteFile(ctx, file.S3Key); err != nil {
					logger.Warn("Failed to delete file from S3",
						zap.String("file_id", fileID),
						zap.String("s3_key", file.S3Key),
						zap.Error(err),
					)
				}
			}
		}
	}

	// Remove from tracking
	for _, fileID := range filesToDelete {
		delete(m.files, fileID)
	}

	if len(filesToDelete) > 0 {
		logger.Info("Expired files cleaned up", zap.Int("count", len(filesToDelete)))
	}
}

// rotateFiles performs daily rotation - can archive old files
func (m *Manager) rotateFiles() {
	logger.Info("Starting daily file rotation")

	m.mu.RLock()
	defer m.mu.RUnlock()

	// List all files in download directory
	entries, err := os.ReadDir(m.downloadDir)
	if err != nil {
		logger.Error("Failed to read download directory",
			zap.String("dir", m.downloadDir),
			zap.Error(err),
		)
		return
	}

	now := time.Now()
	deletedCount := 0

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		fullPath := filepath.Join(m.downloadDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Delete files older than 24 hours
		if now.Sub(info.ModTime()) > 24*time.Hour {
			if err := os.Remove(fullPath); err != nil {
				logger.Warn("Failed to delete rotated file",
					zap.String("path", fullPath),
					zap.Error(err),
				)
			} else {
				deletedCount++
			}
		}
	}

	logger.Info("Daily file rotation completed", zap.Int("deleted_count", deletedCount))
}

// Stop stops the file manager and cleanup routines
func (m *Manager) Stop() {
	m.cleanupTick.Stop()
	m.rotationTick.Stop()
	close(m.done)

	logger.Info("File manager stopped")
}

// GenerateFileID generates a unique file ID
func GenerateFileID(userID int64, filename string) string {
	h := md5.New()
	io.WriteString(h, fmt.Sprintf("%d-%s-%d", userID, filename, time.Now().UnixNano()))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// GetDownloadDir returns the download directory path
func (m *Manager) GetDownloadDir() string {
	return m.downloadDir
}

// GenerateS3Key generates a unique S3 key for file storage
func GenerateS3Key(userID int64, filename string, fileID string) string {
	// Format: uploads/YYYY/MM/DD/userid-fileid-filename
	now := time.Now()
	return fmt.Sprintf("uploads/%04d/%02d/%02d/%d-%s-%s",
		now.Year(), now.Month(), now.Day(),
		userID, fileID, filename)
}
