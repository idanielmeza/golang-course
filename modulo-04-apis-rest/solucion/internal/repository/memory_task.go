package repository

import (
	"context"
	"strings"
	"sync"
	"time"

	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/pkg/response"
)

// InMemoryTaskRepository implements TaskRepository interface
type InMemoryTaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*domain.Task
}

// NewInMemoryTaskRepository creates a new in-memory task repository
func NewInMemoryTaskRepository() *InMemoryTaskRepository {
	return &InMemoryTaskRepository{
		tasks: make(map[string]*domain.Task),
	}
}

// Create creates a new task
func (r *InMemoryTaskRepository) Create(ctx context.Context, task *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	r.tasks[task.ID] = task
	
	return nil
}

// GetByID gets a task by ID
func (r *InMemoryTaskRepository) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	task, exists := r.tasks[id]
	if !exists || task.DeletedAt != nil {
		return nil, errors.ErrTaskNotFound
	}
	
	// Return a copy to avoid mutations
	taskCopy := *task
	return &taskCopy, nil
}

// Update updates a task
func (r *InMemoryTaskRepository) Update(ctx context.Context, id string, updates *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	task, exists := r.tasks[id]
	if !exists || task.DeletedAt != nil {
		return errors.ErrTaskNotFound
	}
	
	// Update fields if provided
	if updates.Title != "" {
		task.Title = updates.Title
	}
	if updates.Description != "" {
		task.Description = updates.Description
	}
	if updates.Status != "" {
		task.Status = updates.Status
	}
	if updates.Priority != "" {
		task.Priority = updates.Priority
	}
	if updates.DueDate != nil {
		task.DueDate = updates.DueDate
	}
	if updates.Tags != nil {
		task.Tags = updates.Tags
	}
	if updates.AssigneeID != nil {
		task.AssigneeID = updates.AssigneeID
	}
	
	task.UpdatedAt = time.Now()
	
	return nil
}

// Delete soft deletes a task
func (r *InMemoryTaskRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	task, exists := r.tasks[id]
	if !exists || task.DeletedAt != nil {
		return errors.ErrTaskNotFound
	}
	
	now := time.Now()
	task.DeletedAt = &now
	task.UpdatedAt = now
	
	return nil
}

// List lists tasks with filters and pagination
func (r *InMemoryTaskRepository) List(ctx context.Context, filters *domain.TaskFilters, params *response.PaginationParams) ([]*domain.Task, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var filteredTasks []*domain.Task
	
	for _, task := range r.tasks {
		// Skip deleted tasks
		if task.DeletedAt != nil {
			continue
		}
		
		// Apply filters
		if !r.matchesFilters(task, filters) {
			continue
		}
		
		taskCopy := *task
		filteredTasks = append(filteredTasks, &taskCopy)
	}
	
	total := len(filteredTasks)
	
	// Apply pagination
	start := params.Offset()
	end := start + params.PerPage
	
	if start >= total {
		return []*domain.Task{}, total, nil
	}
	
	if end > total {
		end = total
	}
	
	return filteredTasks[start:end], total, nil
}

// ListByUser lists tasks created by a user
func (r *InMemoryTaskRepository) ListByUser(ctx context.Context, userID string, params *response.PaginationParams) ([]*domain.Task, int, error) {
	filters := &domain.TaskFilters{
		CreatedBy: &userID,
	}
	return r.List(ctx, filters, params)
}

// ListByAssignee lists tasks assigned to a user
func (r *InMemoryTaskRepository) ListByAssignee(ctx context.Context, assigneeID string, params *response.PaginationParams) ([]*domain.Task, int, error) {
	filters := &domain.TaskFilters{
		AssigneeID: &assigneeID,
	}
	return r.List(ctx, filters, params)
}

// GetStats gets task statistics
func (r *InMemoryTaskRepository) GetStats(ctx context.Context) (*domain.TaskStats, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	stats := &domain.TaskStats{
		ByStatus:   make(map[string]int),
		ByPriority: make(map[string]int),
	}
	
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekFromNow := today.AddDate(0, 0, 7)
	
	for _, task := range r.tasks {
		if task.DeletedAt != nil {
			continue
		}
		
		stats.Total++
		stats.ByStatus[string(task.Status)]++
		stats.ByPriority[string(task.Priority)]++
		
		if task.DueDate != nil {
			if task.DueDate.Before(now) && task.Status != domain.StatusCompleted {
				stats.Overdue++
			}
			if task.DueDate.After(today) && task.DueDate.Before(today.AddDate(0, 0, 1)) {
				stats.DueToday++
			}
			if task.DueDate.After(today) && task.DueDate.Before(weekFromNow) {
				stats.DueThisWeek++
			}
		}
	}
	
	return stats, nil
}

// GetUserStats gets statistics for a specific user
func (r *InMemoryTaskRepository) GetUserStats(ctx context.Context, userID string) (*domain.UserStats, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	stats := &domain.UserStats{
		ByStatus:   make(map[string]int),
		ByPriority: make(map[string]int),
	}
	
	var completionTimes []time.Duration
	
	for _, task := range r.tasks {
		if task.DeletedAt != nil {
			continue
		}
		
		// Tasks created by user
		if task.CreatedBy == userID {
			stats.TasksCreated++
		}
		
		// Tasks assigned to user
		if task.AssigneeID != nil && *task.AssigneeID == userID {
			stats.TasksAssigned++
			stats.ByStatus[string(task.Status)]++
			stats.ByPriority[string(task.Priority)]++
			
			if task.Status == domain.StatusCompleted {
				stats.TasksCompleted++
				// Calculate completion time
				completionTime := task.UpdatedAt.Sub(task.CreatedAt)
				completionTimes = append(completionTimes, completionTime)
			}
		}
	}
	
	// Calculate average completion time
	if len(completionTimes) > 0 {
		var total time.Duration
		for _, t := range completionTimes {
			total += t
		}
		stats.AverageCompletionTime = total.Hours() / float64(len(completionTimes))
	}
	
	return stats, nil
}

// matchesFilters checks if a task matches the given filters
func (r *InMemoryTaskRepository) matchesFilters(task *domain.Task, filters *domain.TaskFilters) bool {
	if filters == nil {
		return true
	}
	
	// Status filter
	if filters.Status != nil && task.Status != *filters.Status {
		return false
	}
	
	// Priority filter
	if filters.Priority != nil && task.Priority != *filters.Priority {
		return false
	}
	
	// Assignee filter
	if filters.AssigneeID != nil {
		if task.AssigneeID == nil || *task.AssigneeID != *filters.AssigneeID {
			return false
		}
	}
	
	// Created by filter
	if filters.CreatedBy != nil && task.CreatedBy != *filters.CreatedBy {
		return false
	}
	
	// Due date filters
	if filters.DueBefore != nil && (task.DueDate == nil || !task.DueDate.Before(*filters.DueBefore)) {
		return false
	}
	if filters.DueAfter != nil && (task.DueDate == nil || !task.DueDate.After(*filters.DueAfter)) {
		return false
	}
	
	// Tag filter
	if len(filters.Tags) > 0 {
		hasTag := false
		for _, filterTag := range filters.Tags {
			for _, taskTag := range task.Tags {
				if strings.EqualFold(filterTag, taskTag) {
					hasTag = true
					break
				}
			}
			if hasTag {
				break
			}
		}
		if !hasTag {
			return false
		}
	}
	
	// Search filter
	if filters.Search != "" {
		search := strings.ToLower(filters.Search)
		title := strings.ToLower(task.Title)
		description := strings.ToLower(task.Description)
		
		if !strings.Contains(title, search) && !strings.Contains(description, search) {
			return false
		}
	}
	
	return true
}