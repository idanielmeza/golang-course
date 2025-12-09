package repository

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/pkg/response"
)

// InMemoryUserRepository implements UserRepository interface
type InMemoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

// NewInMemoryUserRepository creates a new in-memory user repository
func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: make(map[string]*domain.User),
	}
}

// Create creates a new user
func (r *InMemoryUserRepository) Create(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Check if email already exists
	for _, u := range r.users {
		if u.Email == user.Email {
			return errors.ErrDuplicateEmail
		}
	}
	
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	r.users[user.ID] = user
	
	return nil
}

// GetByID gets a user by ID
func (r *InMemoryUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	user, exists := r.users[id]
	if !exists {
		return nil, errors.ErrUserNotFound
	}
	
	// Return a copy to avoid mutations
	userCopy := *user
	return &userCopy, nil
}

// GetByEmail gets a user by email
func (r *InMemoryUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	for _, user := range r.users {
		if strings.EqualFold(user.Email, email) {
			// Return a copy to avoid mutations
			userCopy := *user
			return &userCopy, nil
		}
	}
	
	return nil, errors.ErrUserNotFound
}

// Update updates a user
func (r *InMemoryUserRepository) Update(ctx context.Context, id string, updates *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	user, exists := r.users[id]
	if !exists {
		return errors.ErrUserNotFound
	}
	
	// Check if email is being changed and is already in use
	if updates.Email != "" && updates.Email != user.Email {
		for _, u := range r.users {
			if u.ID != id && strings.EqualFold(u.Email, updates.Email) {
				return errors.ErrDuplicateEmail
			}
		}
		user.Email = updates.Email
	}
	
	// Update fields if provided
	if updates.Name != "" {
		user.Name = updates.Name
	}
	if updates.Role != "" {
		user.Role = updates.Role
	}
	user.Active = updates.Active
	user.UpdatedAt = time.Now()
	
	return nil
}

// Delete deletes a user
func (r *InMemoryUserRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.users[id]; !exists {
		return errors.ErrUserNotFound
	}
	
	delete(r.users, id)
	return nil
}

// List lists users with pagination
func (r *InMemoryUserRepository) List(ctx context.Context, params *response.PaginationParams) ([]*domain.User, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// Convert map to slice
	var users []*domain.User
	for _, user := range r.users {
		userCopy := *user
		users = append(users, &userCopy)
	}
	
	// Sort by created_at desc by default
	// In a real implementation, you would sort based on params.Sort
	
	total := len(users)
	
	// Apply pagination
	start := params.Offset()
	end := start + params.PerPage
	
	if start >= total {
		return []*domain.User{}, total, nil
	}
	
	if end > total {
		end = total
	}
	
	return users[start:end], total, nil
}