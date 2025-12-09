package domain

import (
	"time"
)

// Task represents a task in the system
type Task struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      TaskStatus   `json:"status"`
	Priority    TaskPriority `json:"priority"`
	DueDate     *time.Time   `json:"due_date,omitempty"`
	Tags        []string     `json:"tags"`
	AssigneeID  *string      `json:"assignee_id,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	CreatedBy   string       `json:"created_by"`
	DeletedAt   *time.Time   `json:"-"` // Soft delete
}

// TaskStatus represents the status of a task
type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted  TaskStatus = "completed"
	StatusCancelled  TaskStatus = "cancelled"
)

// IsValid checks if the status is valid
func (s TaskStatus) IsValid() bool {
	switch s {
	case StatusPending, StatusInProgress, StatusCompleted, StatusCancelled:
		return true
	default:
		return false
	}
}

// TaskPriority represents the priority of a task
type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
	PriorityUrgent TaskPriority = "urgent"
)

// IsValid checks if the priority is valid
func (p TaskPriority) IsValid() bool {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh, PriorityUrgent:
		return true
	default:
		return false
	}
}

// CreateTaskRequest represents the request to create a task
type CreateTaskRequest struct {
	Title       string       `json:"title" validate:"required,min=1,max=200"`
	Description string       `json:"description" validate:"max=1000"`
	Priority    TaskPriority `json:"priority" validate:"required,task_priority"`
	DueDate     *time.Time   `json:"due_date,omitempty" validate:"omitempty,future_date"`
	Tags        []string     `json:"tags,omitempty" validate:"max=10,dive,min=1,max=50"`
	AssigneeID  *string      `json:"assignee_id,omitempty" validate:"omitempty,uuid"`
}

// UpdateTaskRequest represents the request to update a task
type UpdateTaskRequest struct {
	Title       *string       `json:"title,omitempty" validate:"omitempty,min=1,max=200"`
	Description *string       `json:"description,omitempty" validate:"omitempty,max=1000"`
	Status      *TaskStatus   `json:"status,omitempty" validate:"omitempty,task_status"`
	Priority    *TaskPriority `json:"priority,omitempty" validate:"omitempty,task_priority"`
	DueDate     **time.Time   `json:"due_date,omitempty" validate:"omitempty"`
	Tags        *[]string     `json:"tags,omitempty" validate:"omitempty,max=10,dive,min=1,max=50"`
	AssigneeID  **string      `json:"assignee_id,omitempty" validate:"omitempty"`
}

// UpdateStatusRequest represents the request to update task status
type UpdateStatusRequest struct {
	Status TaskStatus `json:"status" validate:"required,task_status"`
}

// AssignTaskRequest represents the request to assign a task
type AssignTaskRequest struct {
	AssigneeID *string `json:"assignee_id" validate:"omitempty,uuid"`
}

// TaskFilters represents filters for listing tasks
type TaskFilters struct {
	Status      *TaskStatus   `query:"status" validate:"omitempty,task_status"`
	Priority    *TaskPriority `query:"priority" validate:"omitempty,task_priority"`
	AssigneeID  *string       `query:"assignee_id" validate:"omitempty,uuid"`
	Tags        []string      `query:"tags" validate:"omitempty,max=10,dive,min=1,max=50"`
	CreatedBy   *string       `query:"created_by" validate:"omitempty,uuid"`
	DueBefore   *time.Time    `query:"due_before" validate:"omitempty"`
	DueAfter    *time.Time    `query:"due_after" validate:"omitempty"`
	Search      string        `query:"search" validate:"omitempty,max=100"`
}