package domain

import (
	"orderprocessing/internal/errors"
	"regexp"
	"time"
)

type Customer struct {
	ID          string
	Name        string
	Email       string
	CreditLimit float64
	CreditUsed  float64
	Active      bool
	CreatedAt   time.Time
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Validate valida los datos del cliente
func (c *Customer) Validate() error {
	valErr := errors.NewValidationError()
	
	if c.Name == "" {
		valErr.AddFieldError("name", "name is required")
	}
	
	if c.Email == "" {
		valErr.AddFieldError("email", "email is required")
	} else if !emailRegex.MatchString(c.Email) {
		valErr.AddFieldError("email", "email format is invalid")
	}
	
	if c.CreditLimit < 0 {
		valErr.AddFieldError("credit_limit", "credit limit cannot be negative")
	}
	
	if c.CreditUsed < 0 {
		valErr.AddFieldError("credit_used", "credit used cannot be negative")
	}
	
	if c.CreditUsed > c.CreditLimit {
		valErr.AddFieldError("credit_used", "credit used cannot exceed credit limit")
	}
	
	if valErr.HasErrors() {
		return valErr
	}
	
	return nil
}

// AvailableCredit retorna el crédito disponible
func (c *Customer) AvailableCredit() float64 {
	return c.CreditLimit - c.CreditUsed
}

// CanAfford verifica si el cliente puede pagar un monto
func (c *Customer) CanAfford(amount float64) bool {
	return c.Active && c.AvailableCredit() >= amount
}

// UseCredit usa parte del crédito del cliente
func (c *Customer) UseCredit(amount float64) error {
	if !c.Active {
		return errors.NewBusinessError(
			"CUSTOMER_INACTIVE",
			"customer is not active",
			nil,
		).WithDetails("customer_id", c.ID)
	}
	
	if !c.CanAfford(amount) {
		return &errors.CreditError{
			CustomerID:    c.ID,
			OrderAmount:   amount,
			CreditLimit:   c.CreditLimit,
			CurrentCredit: c.CreditUsed,
		}
	}
	
	c.CreditUsed += amount
	return nil
}

// ReleaseCredit libera crédito usado
func (c *Customer) ReleaseCredit(amount float64) error {
	if amount > c.CreditUsed {
		return errors.NewBusinessError(
			"INVALID_CREDIT_RELEASE",
			"cannot release more credit than used",
			nil,
		).WithDetails("amount", amount).WithDetails("credit_used", c.CreditUsed)
	}
	
	c.CreditUsed -= amount
	return nil
}