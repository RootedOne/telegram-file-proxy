package main

import (
	"sync"
	"sync/atomic"
)

// StatusTracker tracks bot status and metrics
type StatusTracker struct {
	processedFiles  int64
	failedFiles     int64
	successfulFiles int64
	activeWorkers   int32
	totalUsers      int64
	mu              sync.RWMutex
}

// NewStatusTracker creates a new status tracker
func NewStatusTracker() *StatusTracker {
	return &StatusTracker{}
}

// IncrementProcessed increments processed file count
func (st *StatusTracker) IncrementProcessed() {
	atomic.AddInt64(&st.processedFiles, 1)
}

// IncrementFailed increments failed file count
func (st *StatusTracker) IncrementFailed() {
	atomic.AddInt64(&st.failedFiles, 1)
}

// IncrementSuccessful increments successful file count
func (st *StatusTracker) IncrementSuccessful() {
	atomic.AddInt64(&st.successfulFiles, 1)
}

// SetActiveWorkers sets the number of active workers
func (st *StatusTracker) SetActiveWorkers(count int32) {
	atomic.StoreInt32(&st.activeWorkers, count)
}

// GetStats returns current statistics
func (st *StatusTracker) GetStats() map[string]interface{} {
	st.mu.RLock()
	defer st.mu.RUnlock()

	return map[string]interface{}{
		"processed_files":    atomic.LoadInt64(&st.processedFiles),
		"failed_files":       atomic.LoadInt64(&st.failedFiles),
		"successful_files":   atomic.LoadInt64(&st.successfulFiles),
		"active_workers":     atomic.LoadInt32(&st.activeWorkers),
		"total_unique_users": atomic.LoadInt64(&st.totalUsers),
	}
}
