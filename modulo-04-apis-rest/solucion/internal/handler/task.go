package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/schema"
	
	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/internal/middleware"
	"task-api/internal/service"
	"task-api/internal/validator"
	"task-api/pkg/response"
)

// TaskHandler handles task endpoints
type TaskHandler struct {
	taskService *service.TaskService
	validator   *validator.Validator
	decoder     *schema.Decoder
}

// NewTaskHandler creates a new task handler
func NewTaskHandler(taskService *service.TaskService, validator *validator.Validator) *TaskHandler {
	decoder := schema.NewDecoder()
	decoder.IgnoreUnknownKeys(true)
	
	return &TaskHandler{
		taskService: taskService,
		validator:   validator,
		decoder:     decoder,
	}
}

// Create creates a new task
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	
	var req domain.CreateTaskRequest
	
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
	
	// Create task
	task, err := h.taskService.Create(r.Context(), userID, &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusCreated, task)
}

// GetByID gets a task by ID
func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	
	task, err := h.taskService.GetByID(r.Context(), taskID)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, task)
}

// Update updates a task
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	
	var req domain.UpdateTaskRequest
	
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
	
	// Update task
	task, err := h.taskService.Update(r.Context(), taskID, &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, task)
}

// UpdateStatus updates task status
func (h *TaskHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	
	var req domain.UpdateStatusRequest
	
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
	
	// Update status
	task, err := h.taskService.UpdateStatus(r.Context(), taskID, &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, task)
}

// AssignTask assigns a task to a user
func (h *TaskHandler) AssignTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	
	var req domain.AssignTaskRequest
	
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
	
	// Assign task
	task, err := h.taskService.AssignTask(r.Context(), taskID, &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, task)
}

// Delete deletes a task
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	
	if err := h.taskService.Delete(r.Context(), taskID); err != nil {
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

// List lists tasks with filters
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	// Parse filters
	var filters domain.TaskFilters
	if err := h.decoder.Decode(&filters, r.URL.Query()); err != nil {
		response.Error(w, http.StatusBadRequest, errors.ErrInvalidInput.Code, "Invalid query parameters")
		return
	}
	
	// Validate filters
	if err := h.validator.Validate(&filters); err != nil {
		validationErrors := validator.ExtractValidationErrors(err)
		response.ErrorWithDetails(w, http.StatusBadRequest, 
			errors.ErrValidation.Code, 
			errors.ErrValidation.Message,
			map[string]interface{}{"errors": validationErrors})
		return
	}
	
	// Parse pagination params
	params := &response.PaginationParams{}
	if err := parseQueryParams(r, params); err != nil {
		response.Error(w, http.StatusBadRequest, errors.ErrInvalidInput.Code, err.Error())
		return
	}
	params.SetDefaults()
	
	// Get tasks
	tasks, total, err := h.taskService.List(r.Context(), &filters, params)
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
		"tasks": tasks,
	}, meta)
}

// Helper function to parse query parameters
func parseQueryParams(r *http.Request, params *response.PaginationParams) error {
	query := r.URL.Query()
	
	if page := query.Get("page"); page != "" {
		p, err := strconv.Atoi(page)
		if err != nil {
			return err
		}
		params.Page = p
	}
	
	if perPage := query.Get("per_page"); perPage != "" {
		pp, err := strconv.Atoi(perPage)
		if err != nil {
			return err
		}
		params.PerPage = pp
	}
	
	params.Sort = query.Get("sort")
	params.Order = query.Get("order")
	
	return nil
}