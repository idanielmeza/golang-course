package repository

import (
	"context"
	"sync"
	"time"

	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/pkg/response"
)

// InMemoryCommentRepository implements CommentRepository interface
type InMemoryCommentRepository struct {
	mu       sync.RWMutex
	comments map[string]*domain.Comment
}

// NewInMemoryCommentRepository creates a new in-memory comment repository
func NewInMemoryCommentRepository() *InMemoryCommentRepository {
	return &InMemoryCommentRepository{
		comments: make(map[string]*domain.Comment),
	}
}

// Create creates a new comment
func (r *InMemoryCommentRepository) Create(ctx context.Context, comment *domain.Comment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	comment.CreatedAt = time.Now()
	comment.UpdatedAt = time.Now()
	r.comments[comment.ID] = comment
	
	return nil
}

// GetByID gets a comment by ID
func (r *InMemoryCommentRepository) GetByID(ctx context.Context, id string) (*domain.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	comment, exists := r.comments[id]
	if !exists {
		return nil, errors.ErrCommentNotFound
	}
	
	// Return a copy to avoid mutations
	commentCopy := *comment
	return &commentCopy, nil
}

// Delete deletes a comment
func (r *InMemoryCommentRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.comments[id]; !exists {
		return errors.ErrCommentNotFound
	}
	
	delete(r.comments, id)
	return nil
}

// ListByTask lists comments for a task with pagination
func (r *InMemoryCommentRepository) ListByTask(ctx context.Context, taskID string, params *response.PaginationParams) ([]*domain.Comment, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var taskComments []*domain.Comment
	
	for _, comment := range r.comments {
		if comment.TaskID == taskID {
			commentCopy := *comment
			taskComments = append(taskComments, &commentCopy)
		}
	}
	
	total := len(taskComments)
	
	// Sort by created_at asc (oldest first)
	// In a real implementation, you would sort based on params.Sort
	
	// Apply pagination
	start := params.Offset()
	end := start + params.PerPage
	
	if start >= total {
		return []*domain.Comment{}, total, nil
	}
	
	if end > total {
		end = total
	}
	
	return taskComments[start:end], total, nil
}