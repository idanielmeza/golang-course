package domain

import (
	"orderprocessing/internal/errors"
	"time"
)

type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Stock       int
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Validate valida los datos del producto
func (p *Product) Validate() error {
	valErr := errors.NewValidationError()
	
	if p.Name == "" {
		valErr.AddFieldError("name", "name is required")
	}
	
	if p.Price < 0 {
		valErr.AddFieldError("price", "price cannot be negative")
	}
	
	if p.Stock < 0 {
		valErr.AddFieldError("stock", "stock cannot be negative")
	}
	
	if valErr.HasErrors() {
		return valErr
	}
	
	return nil
}

// HasStock verifica si hay stock suficiente
func (p *Product) HasStock(quantity int) bool {
	return p.Active && p.Stock >= quantity
}

// ReserveStock reserva stock del producto
func (p *Product) ReserveStock(quantity int) error {
	if !p.Active {
		return errors.NewBusinessError(
			"PRODUCT_INACTIVE",
			"product is not active",
			nil,
		).WithDetails("product_id", p.ID)
	}
	
	if !p.HasStock(quantity) {
		return &errors.StockError{
			ProductID: p.ID,
			Requested: quantity,
			Available: p.Stock,
		}
	}
	
	p.Stock -= quantity
	p.UpdatedAt = time.Now()
	return nil
}

// ReleaseStock libera stock reservado
func (p *Product) ReleaseStock(quantity int) error {
	if quantity < 0 {
		return errors.NewBusinessError(
			"INVALID_STOCK_RELEASE",
			"cannot release negative stock",
			nil,
		).WithDetails("quantity", quantity)
	}
	
	p.Stock += quantity
	p.UpdatedAt = time.Now()
	return nil
}

// UpdatePrice actualiza el precio del producto
func (p *Product) UpdatePrice(newPrice float64) error {
	if newPrice < 0 {
		return errors.NewBusinessError(
			"INVALID_PRICE",
			"price cannot be negative",
			nil,
		).WithDetails("price", newPrice)
	}
	
	p.Price = newPrice
	p.UpdatedAt = time.Now()
	return nil
}