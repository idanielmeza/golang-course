package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	
	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/internal/middleware"
	"task-api/internal/service"
	"task-api/internal/validator"
	"task-api/pkg/response"
)

// UserHandler handles user endpoints
type UserHandler struct {
	userService *service.UserService
	validator   *validator.Validator
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *service.UserService, validator *validator.Validator) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator,
	}
}

// GetProfile gets the current user's profile
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	
	user, err := h.userService.GetByID(r.Context(), userID)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, user)
}

// GetByID gets a user by ID
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	
	user, err := h.userService.GetByID(r.Context(), userID)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, user)
}

// Update updates a user
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	currentUserID := middleware.GetUserID(r.Context())
	currentUserRole := middleware.GetUserRole(r.Context())
	
	// Check permissions: users can only update themselves, admins can update anyone
	if userID != currentUserID && currentUserRole != "admin" {
		response.Error(w, http.StatusForbidden, 
			errors.ErrInsufficientPermissions.Code, 
			errors.ErrInsufficientPermissions.Message)
		return
	}
	
	var req domain.UpdateUserRequest
	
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
	
	// Update user
	user, err := h.userService.Update(r.Context(), userID, &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, user)
}

// Delete deletes a user (admin only)
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	currentUserID := middleware.GetUserID(r.Context())
	
	if err := h.userService.Delete(r.Context(), userID, currentUserID); err != nil {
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

// List lists users (admin only)
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	// Parse pagination params
	params := &response.PaginationParams{}
	if err := parseQueryParams(r, params); err != nil {
		response.Error(w, http.StatusBadRequest, errors.ErrInvalidInput.Code, err.Error())
		return
	}
	params.SetDefaults()
	
	// Get users
	users, total, err := h.userService.List(r.Context(), params)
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
		"users": users,
	}, meta)
}