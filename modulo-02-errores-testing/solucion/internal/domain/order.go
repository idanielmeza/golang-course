package domain

import (
	"time"
	"orderprocessing/internal/errors"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusFailed     OrderStatus = "failed"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type Order struct {
	ID         string
	CustomerID string
	Items      []OrderItem
	Total      float64
	Status     OrderStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type OrderItem struct {
	ProductID string
	Quantity  int
	Price     float64
	Subtotal  float64
}

// CalculateTotal calcula el total de la orden
func (o *Order) CalculateTotal() {
	total := 0.0
	for i := range o.Items {
		o.Items[i].Subtotal = o.Items[i].Price * float64(o.Items[i].Quantity)
		total += o.Items[i].Subtotal
	}
	o.Total = total
}

// Validate valida la orden
func (o *Order) Validate() error {
	valErr := errors.NewValidationError()
	
	if o.CustomerID == "" {
		valErr.AddFieldError("customer_id", "customer ID is required")
	}
	
	if len(o.Items) == 0 {
		valErr.AddFieldError("items", "order must have at least one item")
	}
	
	for i, item := range o.Items {
		if item.ProductID == "" {
			valErr.AddFieldError("items", "product ID is required for all items")
		}
		if item.Quantity <= 0 {
			valErr.AddFieldError("items", "quantity must be greater than 0")
		}
		if item.Price < 0 {
			valErr.AddFieldError("items", "price cannot be negative")
		}
		if item.ProductID != "" && item.Quantity > 0 && item.Price >= 0 {
			// Si el item es válido, no agregamos error
		} else if i == 0 {
			// Solo agregamos el error una vez, no por cada item inválido
			break
		}
	}
	
	if valErr.HasErrors() {
		return valErr
	}
	
	return nil
}

// CanProcess verifica si la orden puede ser procesada
func (o *Order) CanProcess() bool {
	return o.Status == OrderStatusPending
}

// CanCancel verifica si la orden puede ser cancelada
func (o *Order) CanCancel() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusProcessing
}

// Process marca la orden como en proceso
func (o *Order) Process() error {
	if !o.CanProcess() {
		return errors.NewBusinessError(
			"ORDER_INVALID_STATE",
			"order cannot be processed in current state",
			errors.ErrInvalidOrderStatus,
		).WithDetails("current_status", string(o.Status))
	}
	
	o.Status = OrderStatusProcessing
	o.UpdatedAt = time.Now()
	return nil
}

// Complete marca la orden como completada
func (o *Order) Complete() error {
	if o.Status != OrderStatusProcessing {
		return errors.NewBusinessError(
			"ORDER_INVALID_STATE",
			"order must be in processing state to complete",
			errors.ErrInvalidOrderStatus,
		).WithDetails("current_status", string(o.Status))
	}
	
	o.Status = OrderStatusCompleted
	o.UpdatedAt = time.Now()
	return nil
}

// Fail marca la orden como fallida
func (o *Order) Fail(reason string) error {
	if o.Status != OrderStatusProcessing {
		return errors.NewBusinessError(
			"ORDER_INVALID_STATE",
			"order must be in processing state to fail",
			errors.ErrInvalidOrderStatus,
		).WithDetails("current_status", string(o.Status))
	}
	
	o.Status = OrderStatusFailed
	o.UpdatedAt = time.Now()
	return nil
}

// Cancel cancela la orden
func (o *Order) Cancel() error {
	if !o.CanCancel() {
		return errors.NewBusinessError(
			"ORDER_INVALID_STATE",
			"order cannot be cancelled in current state",
			errors.ErrInvalidOrderStatus,
		).WithDetails("current_status", string(o.Status))
	}
	
	o.Status = OrderStatusCancelled
	o.UpdatedAt = time.Now()
	return nil
}