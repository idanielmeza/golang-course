package service

import (
	"context"

	"task-api/internal/domain"
	"task-api/internal/repository"
)

// StatsService handles statistics operations
type StatsService struct {
	taskRepo repository.TaskRepository
}

// NewStatsService creates a new stats service
func NewStatsService(taskRepo repository.TaskRepository) *StatsService {
	return &StatsService{
		taskRepo: taskRepo,
	}
}

// GetOverview gets general task statistics
func (s *StatsService) GetOverview(ctx context.Context) (*domain.TaskStats, error) {
	return s.taskRepo.GetStats(ctx)
}

// GetUserStats gets statistics for a specific user
func (s *StatsService) GetUserStats(ctx context.Context, userID string) (*domain.UserStats, error) {
	return s.taskRepo.GetUserStats(ctx, userID)
}