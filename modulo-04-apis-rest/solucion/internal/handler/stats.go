package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	
	"task-api/internal/errors"
	"task-api/internal/service"
	"task-api/pkg/response"
)

// StatsHandler handles statistics endpoints
type StatsHandler struct {
	statsService *service.StatsService
}

// NewStatsHandler creates a new stats handler
func NewStatsHandler(statsService *service.StatsService) *StatsHandler {
	return &StatsHandler{
		statsService: statsService,
	}
}

// GetOverview gets general task statistics
func (h *StatsHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	stats, err := h.statsService.GetOverview(r.Context())
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, stats)
}

// GetUserStats gets statistics for a specific user
func (h *StatsHandler) GetUserStats(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	
	stats, err := h.statsService.GetUserStats(r.Context(), userID)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, stats)
}