package handler

import (
	"encoding/json"
	"net/http"

	"task-api/internal/domain"
	"task-api/internal/errors"
	"task-api/internal/service"
	"task-api/internal/validator"
	"task-api/pkg/response"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *service.AuthService
	validator   *validator.Validator
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService, validator *validator.Validator) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validator:   validator,
	}
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateUserRequest
	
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
	
	// Register user
	authResp, err := h.authService.Register(r.Context(), &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusCreated, authResp)
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	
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
	
	// Login user
	authResp, err := h.authService.Login(r.Context(), &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, authResp)
}

// Refresh handles token refresh
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req domain.RefreshTokenRequest
	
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
	
	// Refresh token
	authResp, err := h.authService.RefreshToken(r.Context(), &req)
	if err != nil {
		if apiErr, ok := errors.IsAPIError(err); ok {
			response.Error(w, apiErr.StatusCode, apiErr.Code, apiErr.Message)
			return
		}
		response.Error(w, http.StatusInternalServerError, 
			errors.ErrInternal.Code, errors.ErrInternal.Message)
		return
	}
	
	response.JSON(w, http.StatusOK, authResp)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// In a JWT-based system, logout is typically handled client-side
	// by removing the tokens. However, we can implement token blacklisting
	// or just return a success response.
	
	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}