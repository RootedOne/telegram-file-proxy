package access

import (
	"testing"
)

func TestAccessControlIsAllowed(t *testing.T) {
	allowedUsers := []int64{123, 456, 789}
	ac := New(allowedUsers)

	// Test allowed user
	if !ac.IsAllowed(123) {
		t.Error("User 123 should be allowed")
	}

	// Test disallowed user
	if ac.IsAllowed(999) {
		t.Error("User 999 should not be allowed")
	}
}

func TestAccessControlAddRemove(t *testing.T) {
	ac := New([]int64{})

	// Initially not allowed
	if ac.IsAllowed(100) {
		t.Error("User 100 should not be allowed initially")
	}

	// Add user
	ac.AddUser(100)
	if !ac.IsAllowed(100) {
		t.Error("User 100 should be allowed after adding")
	}

	// Remove user
	ac.RemoveUser(100)
	if ac.IsAllowed(100) {
		t.Error("User 100 should not be allowed after removing")
	}
}

func TestAccessControlGetAllowedUsers(t *testing.T) {
	allowedUsers := []int64{123, 456, 789}
	ac := New(allowedUsers)

	users := ac.GetAllowedUsers()
	if len(users) != 3 {
		t.Errorf("Expected 3 allowed users, got %d", len(users))
	}

	// Check all users are present
	userMap := make(map[int64]bool)
	for _, u := range users {
		userMap[u] = true
	}

	for _, expectedUser := range allowedUsers {
		if !userMap[expectedUser] {
			t.Errorf("User %d should be in allowed list", expectedUser)
		}
	}
}
