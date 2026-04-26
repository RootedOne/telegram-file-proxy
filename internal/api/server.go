package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"telegram-file-proxy/internal/config"
	"telegram-file-proxy/internal/file"
	"telegram-file-proxy/internal/models"
	"telegram-file-proxy/pkg/logger"

	"go.uber.org/zap"
)

type Server struct {
	cfg     *config.Config
	fileMgr *file.Manager
	srv     *http.Server
}

func NewServer(cfg *config.Config, fileMgr *file.Manager) *Server {
	return &Server{
		cfg:     cfg,
		fileMgr: fileMgr,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Routes
	mux.HandleFunc("/upload", s.authMiddleware(s.handleUpload))

	addr := fmt.Sprintf(":%s", s.cfg.Port)
	s.srv = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	logger.Info("Starting HTTP server", zap.String("port", s.cfg.Port))
	return s.srv.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	if s.srv != nil {
		logger.Info("Stopping HTTP server gracefully...")
		return s.srv.Shutdown(ctx)
	}
	return nil
}

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != s.cfg.APIKey {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	}
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	err := r.ParseMultipartForm(s.cfg.MaxFileSize)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse form: %v", err), http.StatusBadRequest)
		return
	}

	uploadedFile, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File 'file' is required", http.StatusBadRequest)
		return
	}
	defer uploadedFile.Close()

	if header.Size > s.cfg.MaxFileSize {
		http.Error(w, fmt.Sprintf("File size exceeds limit of %d bytes", s.cfg.MaxFileSize), http.StatusRequestEntityTooLarge)
		return
	}

	filename := header.Filename
	fileID := file.GenerateFileID(filename)
	s3Key := file.GenerateS3Key(filename, fileID)

	localPath := filepath.Join(s.fileMgr.GetDownloadDir(), fileID)

	// Save file locally
	out, err := os.Create(localPath)
	if err != nil {
		logger.Error("Failed to create local file", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	_, err = io.Copy(out, uploadedFile)
	if err != nil {
		logger.Error("Failed to save local file", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Ensure local file is cleaned up when the function returns
	defer func() {
		if err := s.fileMgr.DeleteLocalFile(localPath); err != nil {
			logger.Warn("Failed to delete local file", zap.String("path", localPath), zap.Error(err))
		}
	}()

	// Prepare file data
	fileData := &models.FileData{
		ID:        fileID,
		LocalPath: localPath,
		S3Key:     s3Key,
		S3Bucket:  s.cfg.S3Bucket,
		Status:    "uploading",
		CreatedAt: time.Now(),
		Filename:  filename,
		Size:      header.Size,
	}

	s.fileMgr.SaveFile(fileData)

	// Upload to S3
	ctx := r.Context()
	signedURL, err := s.fileMgr.UploadFileToS3(ctx, fileData)
	if err != nil {
		logger.Error("Failed to upload to S3", zap.Error(err))
		fileData.SetStatus("failed")
		fileData.LastError = err.Error()
		http.Error(w, "Failed to upload to S3", http.StatusInternalServerError)
		return
	}

	// Respond with URL
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"file_id":    fileID,
		"filename":   filename,
		"size":       header.Size,
		"signed_url": signedURL,
		"expires_at": fileData.ExpiresAt,
	})
}
