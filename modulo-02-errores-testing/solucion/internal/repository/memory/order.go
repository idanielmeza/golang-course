package memory

import (
	"context"
	"fmt"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/errors"
	"sync"
	"time"
)

type OrderRepository struct {
	mu      sync.RWMutex
	orders  map[string]*domain.Order
	counter int
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		orders: make(map[string]*domain.Order),
	}
}

func (r *OrderRepository) generateID() string {
	r.counter++
	return fmt.Sprintf("ORD-%d-%d", time.Now().Unix(), r.counter)
}

func (r *OrderRepository) Create(ctx context.Context, order *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if order.ID == "" {
		order.ID = r.generateID()
	}
	
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now()
	}
	order.UpdatedAt = order.CreatedAt
	
	r.orders[order.ID] = order
	return nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	order, exists := r.orders[id]
	if !exists {
		return nil, errors.ErrOrderNotFound
	}
	
	// Retornar una copia para evitar modificaciones concurrentes
	orderCopy := *order
	return &orderCopy, nil
}

func (r *OrderRepository) Update(ctx context.Context, order *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.orders[order.ID]; !exists {
		return errors.ErrOrderNotFound
	}
	
	order.UpdatedAt = time.Now()
	r.orders[order.ID] = order
	return nil
}

func (r *OrderRepository) ListByCustomerID(ctx context.Context, customerID string) ([]*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var orders []*domain.Order
	for _, order := range r.orders {
		if order.CustomerID == customerID {
			orderCopy := *order
			orders = append(orders, &orderCopy)
		}
	}
	
	return orders, nil
}

func (r *OrderRepository) ListByStatus(ctx context.Context, status domain.OrderStatus) ([]*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var orders []*domain.Order
	for _, order := range r.orders {
		if order.Status == status {
			orderCopy := *order
			orders = append(orders, &orderCopy)
		}
	}
	
	return orders, nil
}

// Reset limpia todos los datos (útil para tests)
func (r *OrderRepository) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.orders = make(map[string]*domain.Order)
	r.counter = 0
}