package validator

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"task-api/internal/domain"
)

// Validator wraps the go-playground validator
type Validator struct {
	validator *validator.Validate
}

// New creates a new validator instance
func New() *Validator {
	v := validator.New()
	
	// Register custom validators
	v.RegisterValidation("password", validatePassword)
	v.RegisterValidation("task_status", validateTaskStatus)
	v.RegisterValidation("task_priority", validateTaskPriority)
	v.RegisterValidation("future_date", validateFutureDate)
	v.RegisterValidation("user_role", validateUserRole)
	
	return &Validator{validator: v}
}

// Validate validates a struct
func (v *Validator) Validate(i interface{}) error {
	if err := v.validator.Struct(i); err != nil {
		return formatValidationErrors(err)
	}
	return nil
}

// Custom validators

func validatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	
	// At least 8 characters
	if len(password) < 8 {
		return false
	}
	
	// At least one uppercase letter
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	// At least one lowercase letter
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	// At least one digit
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	// At least one special character
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+{}\[\]:;"'<>,.?/\\|-]`).MatchString(password)
	
	return hasUpper && hasLower && hasDigit && hasSpecial
}

func validateTaskStatus(fl validator.FieldLevel) bool {
	status := domain.TaskStatus(fl.Field().String())
	return status.IsValid()
}

func validateTaskPriority(fl validator.FieldLevel) bool {
	priority := domain.TaskPriority(fl.Field().String())
	return priority.IsValid()
}

func validateFutureDate(fl validator.FieldLevel) bool {
	date, ok := fl.Field().Interface().(time.Time)
	if !ok {
		return false
	}
	return date.After(time.Now())
}

func validateUserRole(fl validator.FieldLevel) bool {
	role := domain.UserRole(fl.Field().String())
	return role.IsValid()
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// formatValidationErrors formats validation errors into a readable format
func formatValidationErrors(err error) error {
	var errors []ValidationError
	
	for _, err := range err.(validator.ValidationErrors) {
		var message string
		field := strings.ToLower(err.Field())
		
		switch err.Tag() {
		case "required":
			message = fmt.Sprintf("%s is required", field)
		case "email":
			message = fmt.Sprintf("%s must be a valid email address", field)
		case "min":
			message = fmt.Sprintf("%s must be at least %s characters", field, err.Param())
		case "max":
			message = fmt.Sprintf("%s must be at most %s characters", field, err.Param())
		case "password":
			message = "password must be at least 8 characters with uppercase, lowercase, digit and special character"
		case "task_status":
			message = "status must be one of: pending, in_progress, completed, cancelled"
		case "task_priority":
			message = "priority must be one of: low, medium, high, urgent"
		case "future_date":
			message = "due date must be in the future"
		case "user_role":
			message = "role must be one of: admin, user"
		case "uuid":
			message = fmt.Sprintf("%s must be a valid UUID", field)
		case "oneof":
			message = fmt.Sprintf("%s must be one of: %s", field, err.Param())
		case "dive":
			message = fmt.Sprintf("%s contains invalid values", field)
		default:
			message = fmt.Sprintf("%s is invalid", field)
		}
		
		errors = append(errors, ValidationError{
			Field:   field,
			Message: message,
		})
	}
	
	// Convert errors to a readable format
	if len(errors) == 1 {
		return fmt.Errorf("%s", errors[0].Message)
	}
	
	var messages []string
	for _, e := range errors {
		messages = append(messages, e.Message)
	}
	
	return fmt.Errorf("validation failed: %s", strings.Join(messages, "; "))}

// ExtractValidationErrors extracts validation errors for API response
func ExtractValidationErrors(err error) []ValidationError {
	var errors []ValidationError
	
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return errors
	}
	
	for _, err := range validationErrors {
		errors = append(errors, ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: formatFieldError(err),
		})
	}
	
	return errors
}

func formatFieldError(err validator.FieldError) string {
	field := strings.ToLower(err.Field())
	
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", err.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", err.Param())
	case "password":
		return "must contain uppercase, lowercase, digit and special character"
	case "task_status":
		return "must be: pending, in_progress, completed, or cancelled"
	case "task_priority":
		return "must be: low, medium, high, or urgent"
	case "future_date":
		return "must be in the future"
	case "user_role":
		return "must be: admin or user"
	default:
		return "is invalid"
	}
}