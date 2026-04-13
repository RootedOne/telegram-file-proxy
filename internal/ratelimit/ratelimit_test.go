package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllow(t *testing.T) {
	limiter := New(2, 10) // 2 per second, 10 per minute

	// First two should be allowed
	if !limiter.Allow(123) {
		t.Error("First request should be allowed")
	}
	if !limiter.Allow(123) {
		t.Error("Second request should be allowed")
	}

	// Third should be blocked
	if limiter.Allow(123) {
		t.Error("Third request should be blocked (per-second limit)")
	}

	// Different user should not be blocked
	if !limiter.Allow(456) {
		t.Error("Different user should have separate limit")
	}
}

func TestLimiterReset(t *testing.T) {
	limiter := New(1, 5)

	userID := int64(789)
	if !limiter.Allow(userID) {
		t.Error("First request should be allowed")
	}
	if limiter.Allow(userID) {
		t.Error("Second request should be blocked")
	}

	limiter.Reset()

	if !limiter.Allow(userID) {
		t.Error("After reset, request should be allowed")
	}
}

func TestLimiterPerMinute(t *testing.T) {
	limiter := New(100, 5) // Very high per-second, low per-minute

	userID := int64(111)

	// Should be allowed up to 5 per minute
	for i := 0; i < 5; i++ {
		if !limiter.Allow(userID) {
			t.Errorf("Request %d should be allowed", i+1)
		}
	}

	// 6th should be blocked by minute limit
	if limiter.Allow(userID) {
		t.Error("Request 6 should be blocked (per-minute limit)")
	}
}

func TestLimiterGetStats(t *testing.T) {
	limiter := New(2, 10)

	userID := int64(222)
	limiter.Allow(userID)
	limiter.Allow(userID)

	secondCount, minuteCount := limiter.GetUserStats(userID)

	if secondCount != 2 {
		t.Errorf("Expected 2 per-second count, got %d", secondCount)
	}
	if minuteCount != 2 {
		t.Errorf("Expected 2 per-minute count, got %d", minuteCount)
	}
}

func TestLimiterCleanup(t *testing.T) {
	limiter := New(2, 10)

	userID := int64(333)
	limiter.Allow(userID)
	limiter.Allow(userID)

	// Wait for window to expire
	time.Sleep(1100 * time.Millisecond)

	// Should be allowed again
	if !limiter.Allow(userID) {
		t.Error("Request should be allowed after time window expires")
	}
}
