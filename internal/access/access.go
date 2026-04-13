package access

import (
	"sync"
)

// Controller handles user access validation
type Controller struct {
	allowedUsers map[int64]bool
	mu           sync.RWMutex
}

// New creates a new access controller
func New(allowedUserIDs []int64) *Controller {
	ac := &Controller{
		allowedUsers: make(map[int64]bool),
	}

	for _, userID := range allowedUserIDs {
		ac.allowedUsers[userID] = true
	}

	return ac
}

// IsAllowed checks if a user is allowed to use the bot
func (ac *Controller) IsAllowed(userID int64) bool {
	ac.mu.RLock()
	defer ac.mu.RUnlock()

	return ac.allowedUsers[userID]
}

// AddUser adds a user to the allowed list
func (ac *Controller) AddUser(userID int64) {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	ac.allowedUsers[userID] = true
}

// RemoveUser removes a user from the allowed list
func (ac *Controller) RemoveUser(userID int64) {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	delete(ac.allowedUsers, userID)
}

// GetAllowedUsers returns a copy of allowed users list
func (ac *Controller) GetAllowedUsers() []int64 {
	ac.mu.RLock()
	defer ac.mu.RUnlock()

	users := make([]int64, 0, len(ac.allowedUsers))
	for userID := range ac.allowedUsers {
		users = append(users, userID)
	}

	return users
}
