package service

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	
	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/internal/repository"
	"task-api/pkg/response"
)

// UserService handles user operations
type UserService struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// GetByID gets a user by ID
func (s *UserService) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	
	// Clear password before returning
	user.Password = ""
	return user, nil
}

// GetByEmail gets a user by email
func (s *UserService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	
	// Clear password before returning
	user.Password = ""
	return user, nil
}

// Update updates a user
func (s *UserService) Update(ctx context.Context, id string, req *domain.UpdateUserRequest) (*domain.User, error) {
	// Get existing user
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	
	// Prepare updates
	updates := &domain.User{}
	
	if req.Name != nil {
		updates.Name = *req.Name
	}
	
	if req.Email != nil {
		// Check if email is already taken
		existing, _ := s.userRepo.GetByEmail(ctx, *req.Email)
		if existing != nil && existing.ID != id {
			return nil, errors.ErrDuplicateEmail
		}
		updates.Email = *req.Email
	}
	
	if req.Active != nil {
		updates.Active = *req.Active
	}
	
	// Update user
	if err := s.userRepo.Update(ctx, id, updates); err != nil {
		return nil, err
	}
	
	// Get updated user
	user, err = s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	
	// Clear password before returning
	user.Password = ""
	return user, nil
}

// Delete deletes a user
func (s *UserService) Delete(ctx context.Context, id string, requestingUserID string) error {
	// Prevent users from deleting themselves
	if id == requestingUserID {
		return errors.ErrCannotDeleteOwnAccount
	}
	
	// Check if user exists
	if _, err := s.userRepo.GetByID(ctx, id); err != nil {
		return err
	}
	
	return s.userRepo.Delete(ctx, id)
}

// List lists users with pagination
func (s *UserService) List(ctx context.Context, params *response.PaginationParams) ([]*domain.User, int, error) {
	users, total, err := s.userRepo.List(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	
	// Clear passwords before returning
	for _, user := range users {
		user.Password = ""
	}
	
	return users, total, nil
}

// ChangePassword changes a user's password
func (s *UserService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	// Get user with password
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	
	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return errors.ErrInvalidCredentials
	}
	
	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	
	// Update password
	updates := &domain.User{
		Password: string(hashedPassword),
	}
	
	return s.userRepo.Update(ctx, userID, updates)
}