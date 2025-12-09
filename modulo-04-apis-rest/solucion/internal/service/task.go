package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	
	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/internal/repository"
	"task-api/pkg/response"
)

// TaskService handles task operations
type TaskService struct {
	taskRepo repository.TaskRepository
	userRepo repository.UserRepository
}

// NewTaskService creates a new task service
func NewTaskService(taskRepo repository.TaskRepository, userRepo repository.UserRepository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
		userRepo: userRepo,
	}
}

// Create creates a new task
func (s *TaskService) Create(ctx context.Context, userID string, req *domain.CreateTaskRequest) (*domain.Task, error) {
	// Validate assignee if provided
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.GetByID(ctx, *req.AssigneeID)
		if err != nil {
			return nil, errors.ErrUserNotFound
		}
		if !assignee.Active {
			return nil, errors.ErrCannotAssignToInactive
		}
	}
	
	// Create task
	task := &domain.Task{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Status:      domain.StatusPending,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		Tags:        req.Tags,
		AssigneeID:  req.AssigneeID,
		CreatedBy:   userID,
	}
	
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	
	return task, nil
}

// GetByID gets a task by ID
func (s *TaskService) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	return s.taskRepo.GetByID(ctx, id)
}

// Update updates a task
func (s *TaskService) Update(ctx context.Context, id string, req *domain.UpdateTaskRequest) (*domain.Task, error) {
	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	
	// Prepare updates
	updates := &domain.Task{}
	
	if req.Title != nil {
		updates.Title = *req.Title
	}
	
	if req.Description != nil {
		updates.Description = *req.Description
	}
	
	if req.Status != nil {
		// Validate status transition
		if !s.isValidStatusTransition(task.Status, *req.Status) {
			return nil, errors.ErrInvalidStateTransition
		}
		updates.Status = *req.Status
	}
	
	if req.Priority != nil {
		updates.Priority = *req.Priority
	}
	
	if req.DueDate != nil {
		updates.DueDate = *req.DueDate
	}
	
	if req.Tags != nil {
		updates.Tags = *req.Tags
	}
	
	if req.AssigneeID != nil {
		// Validate assignee
		if *req.AssigneeID != nil {
			assignee, err := s.userRepo.GetByID(ctx, **req.AssigneeID)
			if err != nil {
				return nil, errors.ErrUserNotFound
			}
			if !assignee.Active {
				return nil, errors.ErrCannotAssignToInactive
			}
		}
		updates.AssigneeID = *req.AssigneeID
	}
	
	// Update task
	if err := s.taskRepo.Update(ctx, id, updates); err != nil {
		return nil, err
	}
	
	// Get updated task
	return s.taskRepo.GetByID(ctx, id)
}

// UpdateStatus updates task status
func (s *TaskService) UpdateStatus(ctx context.Context, id string, req *domain.UpdateStatusRequest) (*domain.Task, error) {
	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	
	// Validate status transition
	if !s.isValidStatusTransition(task.Status, req.Status) {
		return nil, errors.ErrInvalidStateTransition
	}
	
	// Update status
	updates := &domain.Task{
		Status: req.Status,
	}
	
	if err := s.taskRepo.Update(ctx, id, updates); err != nil {
		return nil, err
	}
	
	// Get updated task
	return s.taskRepo.GetByID(ctx, id)
}

// AssignTask assigns a task to a user
func (s *TaskService) AssignTask(ctx context.Context, id string, req *domain.AssignTaskRequest) (*domain.Task, error) {
	// Get existing task
	if _, err := s.taskRepo.GetByID(ctx, id); err != nil {
		return nil, err
	}
	
	// Validate assignee
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.GetByID(ctx, *req.AssigneeID)
		if err != nil {
			return nil, errors.ErrUserNotFound
		}
		if !assignee.Active {
			return nil, errors.ErrCannotAssignToInactive
		}
	}
	
	// Update assignee
	updates := &domain.Task{
		AssigneeID: req.AssigneeID,
	}
	
	if err := s.taskRepo.Update(ctx, id, updates); err != nil {
		return nil, err
	}
	
	// Get updated task
	return s.taskRepo.GetByID(ctx, id)
}

// Delete deletes a task
func (s *TaskService) Delete(ctx context.Context, id string) error {
	// Check if task exists
	if _, err := s.taskRepo.GetByID(ctx, id); err != nil {
		return err
	}
	
	return s.taskRepo.Delete(ctx, id)
}

// List lists tasks with filters and pagination
func (s *TaskService) List(ctx context.Context, filters *domain.TaskFilters, params *response.PaginationParams) ([]*domain.Task, int, error) {
	return s.taskRepo.List(ctx, filters, params)
}

// ListByUser lists tasks created by a user
func (s *TaskService) ListByUser(ctx context.Context, userID string, params *response.PaginationParams) ([]*domain.Task, int, error) {
	return s.taskRepo.ListByUser(ctx, userID, params)
}

// ListByAssignee lists tasks assigned to a user
func (s *TaskService) ListByAssignee(ctx context.Context, assigneeID string, params *response.PaginationParams) ([]*domain.Task, int, error) {
	return s.taskRepo.ListByAssignee(ctx, assigneeID, params)
}

// isValidStatusTransition checks if a status transition is valid
func (s *TaskService) isValidStatusTransition(from, to domain.TaskStatus) bool {
	transitions := map[domain.TaskStatus][]domain.TaskStatus{
		domain.StatusPending: {
			domain.StatusInProgress,
			domain.StatusCancelled,
		},
		domain.StatusInProgress: {
			domain.StatusCompleted,
			domain.StatusCancelled,
			domain.StatusPending, // Allow moving back to pending
		},
		domain.StatusCompleted: {
			domain.StatusInProgress, // Allow reopening
		},
		domain.StatusCancelled: {
			domain.StatusPending, // Allow reactivating
		},
	}
	
	allowedTransitions, exists := transitions[from]
	if !exists {
		return false
	}
	
	for _, allowed := range allowedTransitions {
		if allowed == to {
			return true
		}
	}
	
	return false
}