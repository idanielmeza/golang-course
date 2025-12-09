package repository

import (
	"context"
	"task-api/internal/domain"
	"task-api/pkg/response"
)

// UserRepository defines the interface for user repository
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, id string, user *domain.User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, params *response.PaginationParams) ([]*domain.User, int, error)
}

// TaskRepository defines the interface for task repository
type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id string) (*domain.Task, error)
	Update(ctx context.Context, id string, task *domain.Task) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters *domain.TaskFilters, params *response.PaginationParams) ([]*domain.Task, int, error)
	ListByUser(ctx context.Context, userID string, params *response.PaginationParams) ([]*domain.Task, int, error)
	ListByAssignee(ctx context.Context, assigneeID string, params *response.PaginationParams) ([]*domain.Task, int, error)
	GetStats(ctx context.Context) (*domain.TaskStats, error)
	GetUserStats(ctx context.Context, userID string) (*domain.UserStats, error)
}

// CommentRepository defines the interface for comment repository
type CommentRepository interface {
	Create(ctx context.Context, comment *domain.Comment) error
	GetByID(ctx context.Context, id string) (*domain.Comment, error)
	Delete(ctx context.Context, id string) error
	ListByTask(ctx context.Context, taskID string, params *response.PaginationParams) ([]*domain.Comment, int, error)
}