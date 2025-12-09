package domain

import (
	"time"
)

// Comment represents a comment on a task
type Comment struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	UserID    string    `json:"user_id"`
	User      *User     `json:"user,omitempty"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateCommentRequest represents the request to create a comment
type CreateCommentRequest struct {
	Content string `json:"content" validate:"required,min=1,max=500"`
}

// TaskStats represents statistics for tasks
type TaskStats struct {
	Total       int            `json:"total"`
	ByStatus    map[string]int `json:"by_status"`
	ByPriority  map[string]int `json:"by_priority"`
	Overdue     int            `json:"overdue"`
	DueToday    int            `json:"due_today"`
	DueThisWeek int            `json:"due_this_week"`
}

// UserStats represents statistics for a user
type UserStats struct {
	TasksCreated  int            `json:"tasks_created"`
	TasksAssigned int            `json:"tasks_assigned"`
	TasksCompleted int           `json:"tasks_completed"`
	ByStatus      map[string]int `json:"by_status"`
	ByPriority    map[string]int `json:"by_priority"`
	AverageCompletionTime float64 `json:"average_completion_time_hours"`
}