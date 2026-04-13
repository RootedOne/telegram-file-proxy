package models

import (
	"sync"
	"time"
)

// User represents a Telegram user
type User struct {
	ID       int64
	Username string
}

// FileData represents a file being processed
type FileData struct {
	ID             string    // unique identifier
	UserID         int64     // telegram user id
	TelegramFileID string    // telegram file id
	LocalPath      string    // local download path
	S3Key          string    // s3 object key
	S3Bucket       string    // s3 bucket name
	S3SignedURL    string    // signed url for download
	Status         string    // downloading, uploaded, failed
	CreatedAt      time.Time // file creation time
	ExpiresAt      time.Time // signed url expiration time
	S3UploadedAt   time.Time // when uploaded to s3
	Size           int64     // file size in bytes
	Filename       string    // original filename
	MessageID      int       // telegram message id for confirmation
	RetryCount     int       // number of retry attempts
	MaxRetries     int       // max retry attempts
	LastError      string    // last error message
	mu             sync.RWMutex
}

// GetStatus safely returns current status
func (f *FileData) GetStatus() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.Status
}

// SetStatus safely updates status
func (f *FileData) SetStatus(status string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Status = status
}

// Message represents a telegram message to send
type Message struct {
	ChatID           int64
	Text             string
	ReplyToMessageID int
	ParseMode        string
}

// RateLimitKey represents a rate limit entry
type RateLimitKey struct {
	UserID    int64
	Timestamp time.Time
}

// ProcessingRequest represents a file processing request
type ProcessingRequest struct {
	UserID         int64
	TelegramFileID string
	Filename       string
	MessageID      int
}

// ConfirmationStatus represents message confirmation status
type ConfirmationStatus struct {
	MessageID     int
	UserID        int64
	Status        string // pending, sent, failed
	CreatedAt     time.Time
	LastAttemptAt time.Time
	RetryCount    int
	MaxRetries    int
	mu            sync.RWMutex
}

// GetStatus safely returns confirmation status
func (cs *ConfirmationStatus) GetStatus() string {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.Status
}

// SetStatus safely updates confirmation status
func (cs *ConfirmationStatus) SetStatus(status string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.Status = status
	cs.LastAttemptAt = time.Now()
}

// IncrementRetry safely increments retry count
func (cs *ConfirmationStatus) IncrementRetry() int {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.RetryCount++
	cs.LastAttemptAt = time.Now()
	return cs.RetryCount
}
