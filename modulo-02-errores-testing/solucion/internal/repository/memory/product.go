package memory

import (
	"context"
	"fmt"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/errors"
	"sync"
	"time"
)

type ProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
	counter  int
}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: make(map[string]*domain.Product),
	}
}

func (r *ProductRepository) generateID() string {
	r.counter++
	return fmt.Sprintf("PROD-%d-%d", time.Now().Unix(), r.counter)
}

func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if product.ID == "" {
		product.ID = r.generateID()
	}
	
	if product.CreatedAt.IsZero() {
		product.CreatedAt = time.Now()
	}
	product.UpdatedAt = product.CreatedAt
	
	r.products[product.ID] = product
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	product, exists := r.products[id]
	if !exists {
		return nil, errors.ErrProductNotFound
	}
	
	// Retornar una copia
	productCopy := *product
	return &productCopy, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.products[product.ID]; !exists {
		return errors.ErrProductNotFound
	}
	
	product.UpdatedAt = time.Now()
	r.products[product.ID] = product
	return nil
}

func (r *ProductRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var products []*domain.Product
	for _, id := range ids {
		if product, exists := r.products[id]; exists {
			productCopy := *product
			products = append(products, &productCopy)
		}
	}
	
	return products, nil
}

func (r *ProductRepository) ListActive(ctx context.Context) ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var products []*domain.Product
	for _, product := range r.products {
		if product.Active {
			productCopy := *product
			products = append(products, &productCopy)
		}
	}
	
	return products, nil
}

// Reset limpia todos los datos (útil para tests)
func (r *ProductRepository) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.products = make(map[string]*domain.Product)
	r.counter = 0
}