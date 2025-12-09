package models

import (
	"errors"
	"fmt"
)

type TaskStatus string
type TaskPriority int

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted  TaskStatus = "completed"
	StatusCancelled  TaskStatus = "cancelled"
)

const (
	PriorityLow    TaskPriority = 1
	PriorityMedium TaskPriority = 3
	PriorityHigh   TaskPriority = 5
)

type Task struct {
	BaseModel
	Title       string
	Description string
	Status      TaskStatus
	Priority    TaskPriority
	AssigneeID  string
	ProjectID   string
}

func (t *Task) Validate() error {
	if t.Title == "" {
		return errors.New("task title cannot be empty")
	}
	
	if len(t.Title) > 100 {
		return errors.New("task title cannot exceed 100 characters")
	}
	
	if t.Status == "" {
		t.Status = StatusPending
	}
	
	if !t.isValidStatus() {
		return fmt.Errorf("invalid status: %s", t.Status)
	}
	
	if t.Priority < PriorityLow || t.Priority > PriorityHigh {
		return fmt.Errorf("invalid priority: %d", t.Priority)
	}
	
	return nil
}

func (t *Task) isValidStatus() bool {
	switch t.Status {
	case StatusPending, StatusInProgress, StatusCompleted, StatusCancelled:
		return true
	default:
		return false
	}
}

func (t *Task) Complete() error {
	if t.Status == StatusCompleted {
		return errors.New("task is already completed")
	}
	if t.Status == StatusCancelled {
		return errors.New("cannot complete a cancelled task")
	}
	t.Status = StatusCompleted
	t.UpdateTimestamps()
	return nil
}

func (t *Task) Cancel() error {
	if t.Status == StatusCompleted {
		return errors.New("cannot cancel a completed task")
	}
	if t.Status == StatusCancelled {
		return errors.New("task is already cancelled")
	}
	t.Status = StatusCancelled
	t.UpdateTimestamps()
	return nil
}

func (t *Task) Start() error {
	if t.Status != StatusPending {
		return fmt.Errorf("can only start pending tasks, current status: %s", t.Status)
	}
	t.Status = StatusInProgress
	t.UpdateTimestamps()
	return nil
}