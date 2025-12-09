package repository

import (
	"context"
	"orderprocessing/internal/domain"
)

// OrderRepository define las operaciones para órdenes
type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	Update(ctx context.Context, order *domain.Order) error
	ListByCustomerID(ctx context.Context, customerID string) ([]*domain.Order, error)
	ListByStatus(ctx context.Context, status domain.OrderStatus) ([]*domain.Order, error)
}

// CustomerRepository define las operaciones para clientes
type CustomerRepository interface {
	Create(ctx context.Context, customer *domain.Customer) error
	GetByID(ctx context.Context, id string) (*domain.Customer, error)
	Update(ctx context.Context, customer *domain.Customer) error
	GetByEmail(ctx context.Context, email string) (*domain.Customer, error)
}

// ProductRepository define las operaciones para productos
type ProductRepository interface {
	Create(ctx context.Context, product *domain.Product) error
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	Update(ctx context.Context, product *domain.Product) error
	GetByIDs(ctx context.Context, ids []string) ([]*domain.Product, error)
	ListActive(ctx context.Context) ([]*domain.Product, error)
}