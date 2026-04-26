package models

import (
	"sync"
	"time"
)

// FileData represents a file being processed
type FileData struct {
	ID           string    // unique identifier
	LocalPath    string    // local download path
	S3Key        string    // s3 object key
	S3Bucket     string    // s3 bucket name
	S3SignedURL  string    // signed url for download
	Status       string    // downloading, uploaded, failed
	CreatedAt    time.Time // file creation time
	ExpiresAt    time.Time // signed url expiration time
	S3UploadedAt time.Time // when uploaded to s3
	Size         int64     // file size in bytes
	Filename     string    // original filename
	LastError    string    // last error message
	mu           sync.RWMutex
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
