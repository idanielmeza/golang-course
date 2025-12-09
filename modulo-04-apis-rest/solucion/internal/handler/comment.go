package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	
	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/internal/middleware"
	"task-api/internal/repository"
	"task-api/internal/validator"
	"task-api/pkg/response"
)

// CommentHandler handles comment endpoints
type CommentHandler struct {
	commentRepo repository.CommentRepository
	taskRepo    repository.TaskRepository
	validator   *validator.Validator
}

// NewCommentHandler creates a new comment handler
func NewCommentHandler(commentRepo repository.CommentRepository, taskRepo repository.TaskRepository, validator *validator.Validator) *CommentHandler {
	return &CommentHandler{
		commentRepo: commentRepo,
		taskRepo:    taskRepo,
		validator:   validator,
	}
}

// Create creates a new comment
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r.Context())
	
	// Check if task exists
	if _, err := h.taskRepo.GetByID(r.Context(), taskID); err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	var req domain.CreateCommentRequest
	
	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, errors.ErrInvalidInput.Code, "Invalid JSON format")
		return
	}
	
	// Validate request
	if err := h.validator.Validate(&req); err != nil {
		validationErrors := validator.ExtractValidationErrors(err)
		response.ErrorWithDetails(w, http.StatusBadRequest, 
			errors.ErrValidation.Code, 
			errors.ErrValidation.Message,
			map[string]interface{}{"errors": validationErrors})
		return
	}
	
	// Create comment
	comment := &domain.Comment{
		ID:      uuid.New().String(),
		TaskID:  taskID,
		UserID:  userID,
		Content: req.Content,
	}
	
	if err := h.commentRepo.Create(r.Context(), comment); err != nil {
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusCreated, comment)
}

// Delete deletes a comment
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	commentID := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r.Context())
	userRole := middleware.GetUserRole(r.Context())
	
	// Get comment
	comment, err := h.commentRepo.GetByID(r.Context(), commentID)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	// Check permissions: users can only delete their own comments, admins can delete any
	if comment.UserID != userID && userRole != "admin" {
		response.Error(w, http.StatusForbidden, 
			errors.ErrInsufficientPermissions.Code, 
			errors.ErrInsufficientPermissions.Message)
		return
	}
	
	if err := h.commentRepo.Delete(r.Context(), commentID); err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.NoContent(w)
}

// ListByTask lists comments for a task
func (h *CommentHandler) ListByTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	
	// Check if task exists
	if _, err := h.taskRepo.GetByID(r.Context(), taskID); err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	// Parse pagination params
	params := &response.PaginationParams{}
	if err := parseQueryParams(r, params); err != nil {
		response.Error(w, http.StatusBadRequest, errors.ErrInvalidInput.Code, err.Error())
		return
	}
	params.SetDefaults()
	
	// Get comments
	comments, total, err := h.commentRepo.ListByTask(r.Context(), taskID, params)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	// Send response with pagination metadata
	meta := &response.Meta{
		Page:       params.Page,
		PerPage:    params.PerPage,
		Total:      total,
		TotalPages: params.CalculateTotalPages(total),
	}
	
	response.JSONWithMeta(w, http.StatusOK, map[string]interface{}{
		"comments": comments,
	}, meta)
}