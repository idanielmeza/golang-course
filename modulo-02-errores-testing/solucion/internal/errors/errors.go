package errors

import (
	"errors"
	"fmt"
)

// Sentinel errors
var (
	ErrOrderNotFound         = errors.New("order not found")
	ErrCustomerNotFound      = errors.New("customer not found")
	ErrProductNotFound       = errors.New("product not found")
	ErrInsufficientStock     = errors.New("insufficient stock")
	ErrCreditLimitExceeded   = errors.New("credit limit exceeded")
	ErrInvalidOrderStatus    = errors.New("invalid order status")
	ErrOrderAlreadyProcessed = errors.New("order already processed")
	ErrPaymentFailed         = errors.New("payment failed")
	ErrInvalidInput          = errors.New("invalid input")
)

// BusinessError representa un error de negocio con contexto adicional
type BusinessError struct {
	Code    string
	Message string
	Details map[string]interface{}
	Err     error
}

func (e *BusinessError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *BusinessError) Unwrap() error {
	return e.Err
}

// NewBusinessError crea un nuevo error de negocio
func NewBusinessError(code, message string, err error) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: message,
		Details: make(map[string]interface{}),
		Err:     err,
	}
}

// WithDetails agrega detalles al error
func (e *BusinessError) WithDetails(key string, value interface{}) *BusinessError {
	e.Details[key] = value
	return e
}

// ValidationError representa errores de validación con campos específicos
type ValidationError struct {
	Fields map[string][]string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %d fields failed validation", len(e.Fields))
}

// NewValidationError crea un nuevo error de validación
func NewValidationError() *ValidationError {
	return &ValidationError{
		Fields: make(map[string][]string),
	}
}

// AddFieldError agrega un error a un campo específico
func (e *ValidationError) AddFieldError(field, message string) {
	e.Fields[field] = append(e.Fields[field], message)
}

// HasErrors verifica si hay errores de validación
func (e *ValidationError) HasErrors() bool {
	return len(e.Fields) > 0
}

// StockError representa un error de stock con información detallada
type StockError struct {
	ProductID string
	Requested int
	Available int
}

func (e *StockError) Error() string {
	return fmt.Sprintf("insufficient stock for product %s: requested %d, available %d",
		e.ProductID, e.Requested, e.Available)
}

// CreditError representa un error de crédito
type CreditError struct {
	CustomerID    string
	OrderAmount   float64
	CreditLimit   float64
	CurrentCredit float64
}

func (e *CreditError) Error() string {
	return fmt.Sprintf("credit limit exceeded for customer %s: order amount %.2f, available credit %.2f",
		e.CustomerID, e.OrderAmount, e.CreditLimit-e.CurrentCredit)
}

// IsBusinessError verifica si un error es un BusinessError
func IsBusinessError(err error) bool {
	var bizErr *BusinessError
	return errors.As(err, &bizErr)
}

// IsValidationError verifica si un error es un ValidationError
func IsValidationError(err error) bool {
	var valErr *ValidationError
	return errors.As(err, &valErr)
}