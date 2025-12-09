package errors

import (
	"fmt"
	"net/http"
)

// APIError represents an API error
type APIError struct {
	Code       string                 `json:"code"`
	Message    string                 `json:"message"`
	StatusCode int                    `json:"-"`
	Details    map[string]interface{} `json:"details,omitempty"`
}

// Error implements the error interface
func (e APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// WithDetails adds details to the error
func (e APIError) WithDetails(details map[string]interface{}) APIError {
	e.Details = details
	return e
}

// Common errors
var (
	// Authentication errors
	ErrUnauthorized = APIError{
		Code:       "UNAUTHORIZED",
		Message:    "Authentication required",
		StatusCode: http.StatusUnauthorized,
	}
	
	ErrInvalidCredentials = APIError{
		Code:       "INVALID_CREDENTIALS",
		Message:    "Invalid email or password",
		StatusCode: http.StatusUnauthorized,
	}
	
	ErrInvalidToken = APIError{
		Code:       "INVALID_TOKEN",
		Message:    "Invalid or expired token",
		StatusCode: http.StatusUnauthorized,
	}
	
	// Authorization errors
	ErrForbidden = APIError{
		Code:       "FORBIDDEN",
		Message:    "Access denied",
		StatusCode: http.StatusForbidden,
	}
	
	ErrInsufficientPermissions = APIError{
		Code:       "INSUFFICIENT_PERMISSIONS",
		Message:    "You don't have permission to perform this action",
		StatusCode: http.StatusForbidden,
	}
	
	// Resource errors
	ErrNotFound = APIError{
		Code:       "NOT_FOUND",
		Message:    "Resource not found",
		StatusCode: http.StatusNotFound,
	}
	
	ErrUserNotFound = APIError{
		Code:       "USER_NOT_FOUND",
		Message:    "User not found",
		StatusCode: http.StatusNotFound,
	}
	
	ErrTaskNotFound = APIError{
		Code:       "TASK_NOT_FOUND",
		Message:    "Task not found",
		StatusCode: http.StatusNotFound,
	}
	
	ErrCommentNotFound = APIError{
		Code:       "COMMENT_NOT_FOUND",
		Message:    "Comment not found",
		StatusCode: http.StatusNotFound,
	}
	
	// Validation errors
	ErrValidation = APIError{
		Code:       "VALIDATION_ERROR",
		Message:    "Validation failed",
		StatusCode: http.StatusBadRequest,
	}
	
	ErrInvalidInput = APIError{
		Code:       "INVALID_INPUT",
		Message:    "Invalid input data",
		StatusCode: http.StatusBadRequest,
	}
	
	ErrDuplicateEmail = APIError{
		Code:       "DUPLICATE_EMAIL",
		Message:    "Email already exists",
		StatusCode: http.StatusConflict,
	}
	
	// Business logic errors
	ErrInvalidStateTransition = APIError{
		Code:       "INVALID_STATE_TRANSITION",
		Message:    "Invalid status transition",
		StatusCode: http.StatusBadRequest,
	}
	
	ErrCannotAssignToInactive = APIError{
		Code:       "CANNOT_ASSIGN_TO_INACTIVE",
		Message:    "Cannot assign task to inactive user",
		StatusCode: http.StatusBadRequest,
	}
	
	ErrCannotDeleteOwnAccount = APIError{
		Code:       "CANNOT_DELETE_OWN_ACCOUNT",
		Message:    "Cannot delete your own account",
		StatusCode: http.StatusBadRequest,
	}
	
	// Rate limiting
	ErrRateLimitExceeded = APIError{
		Code:       "RATE_LIMIT_EXCEEDED",
		Message:    "Too many requests",
		StatusCode: http.StatusTooManyRequests,
	}
	
	// Server errors
	ErrInternal = APIError{
		Code:       "INTERNAL_ERROR",
		Message:    "Internal server error",
		StatusCode: http.StatusInternalServerError,
	}
	
	ErrDatabaseError = APIError{
		Code:       "DATABASE_ERROR",
		Message:    "Database operation failed",
		StatusCode: http.StatusInternalServerError,
	}
)

// NewAPIError creates a new API error
func NewAPIError(code, message string, status int) APIError {
	return APIError{
		Code:       code,
		Message:    message,
		StatusCode: status,
	}
}

// IsAPIError checks if an error is an APIError
func IsAPIError(err error) (*APIError, bool) {
	apiErr, ok := err.(APIError)
	if ok {
		return &apiErr, true
	}
	return nil, false
}