package ratelimit

import (
	"sync"
	"time"
)

// Limiter implements token bucket rate limiting
type Limiter struct {
	perSecond int
	perMinute int

	// per-user tracking
	secondTokens map[int64][]time.Time // timestamps for second window
	minuteTokens map[int64][]time.Time // timestamps for minute window

	mu sync.RWMutex
}

// New creates a new rate limiter
func New(perSecond, perMinute int) *Limiter {
	return &Limiter{
		perSecond:    perSecond,
		perMinute:    perMinute,
		secondTokens: make(map[int64][]time.Time),
		minuteTokens: make(map[int64][]time.Time),
	}
}

// Allow checks if a user is allowed to send a message
func (l *Limiter) Allow(userID int64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	// Check per-second limit
	if !l.checkLimit(userID, now, l.secondTokens, l.perSecond, time.Second) {
		return false
	}

	// Check per-minute limit
	if !l.checkLimit(userID, now, l.minuteTokens, l.perMinute, time.Minute) {
		return false
	}

	// Add to tracking
	l.secondTokens[userID] = append(l.secondTokens[userID], now)
	l.minuteTokens[userID] = append(l.minuteTokens[userID], now)

	return true
}

// checkLimit checks if the user has exceeded the rate limit for a given window
func (l *Limiter) checkLimit(userID int64, now time.Time, tokens map[int64][]time.Time, limit int, window time.Duration) bool {
	cutoff := now.Add(-window)

	// Clean old timestamps
	if userTokens, exists := tokens[userID]; exists {
		validTokens := make([]time.Time, 0, len(userTokens))
		for _, t := range userTokens {
			if t.After(cutoff) {
				validTokens = append(validTokens, t)
			}
		}
		tokens[userID] = validTokens

		if len(validTokens) >= limit {
			return false
		}
	}

	return true
}

// Reset clears all rate limit data (useful for testing)
func (l *Limiter) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.secondTokens = make(map[int64][]time.Time)
	l.minuteTokens = make(map[int64][]time.Time)
}

// GetUserStats returns current stats for a user
func (l *Limiter) GetUserStats(userID int64) (secondCount, minuteCount int) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	now := time.Now()
	cutoffSecond := now.Add(-time.Second)
	cutoffMinute := now.Add(-time.Minute)

	if tokens, exists := l.secondTokens[userID]; exists {
		for _, t := range tokens {
			if t.After(cutoffSecond) {
				secondCount++
			}
		}
	}

	if tokens, exists := l.minuteTokens[userID]; exists {
		for _, t := range tokens {
			if t.After(cutoffMinute) {
				minuteCount++
			}
		}
	}

	return
}
