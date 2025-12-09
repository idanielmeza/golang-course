package memory

import (
	"context"
	"fmt"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/errors"
	"sync"
	"time"
)

type CustomerRepository struct {
	mu        sync.RWMutex
	customers map[string]*domain.Customer
	byEmail   map[string]string // email -> id mapping
	counter   int
}

func NewCustomerRepository() *CustomerRepository {
	return &CustomerRepository{
		customers: make(map[string]*domain.Customer),
		byEmail:   make(map[string]string),
	}
}

func (r *CustomerRepository) generateID() string {
	r.counter++
	return fmt.Sprintf("CUST-%d-%d", time.Now().Unix(), r.counter)
}

func (r *CustomerRepository) Create(ctx context.Context, customer *domain.Customer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Verificar si el email ya existe
	if _, exists := r.byEmail[customer.Email]; exists {
		return errors.NewBusinessError(
			"CUSTOMER_EMAIL_EXISTS",
			"customer with this email already exists",
			nil,
		).WithDetails("email", customer.Email)
	}
	
	if customer.ID == "" {
		customer.ID = r.generateID()
	}
	
	if customer.CreatedAt.IsZero() {
		customer.CreatedAt = time.Now()
	}
	
	r.customers[customer.ID] = customer
	r.byEmail[customer.Email] = customer.ID
	return nil
}

func (r *CustomerRepository) GetByID(ctx context.Context, id string) (*domain.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	customer, exists := r.customers[id]
	if !exists {
		return nil, errors.ErrCustomerNotFound
	}
	
	// Retornar una copia
	customerCopy := *customer
	return &customerCopy, nil
}

func (r *CustomerRepository) Update(ctx context.Context, customer *domain.Customer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	existing, exists := r.customers[customer.ID]
	if !exists {
		return errors.ErrCustomerNotFound
	}
	
	// Si cambió el email, actualizar el índice
	if existing.Email != customer.Email {
		// Verificar que el nuevo email no exista
		if id, exists := r.byEmail[customer.Email]; exists && id != customer.ID {
			return errors.NewBusinessError(
				"CUSTOMER_EMAIL_EXISTS",
				"customer with this email already exists",
				nil,
			).WithDetails("email", customer.Email)
		}
		
		// Eliminar el email anterior del índice
		delete(r.byEmail, existing.Email)
		// Agregar el nuevo email
		r.byEmail[customer.Email] = customer.ID
	}
	
	r.customers[customer.ID] = customer
	return nil
}

func (r *CustomerRepository) GetByEmail(ctx context.Context, email string) (*domain.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	id, exists := r.byEmail[email]
	if !exists {
		return nil, errors.ErrCustomerNotFound
	}
	
	customer := r.customers[id]
	customerCopy := *customer
	return &customerCopy, nil
}

// Reset limpia todos los datos (útil para tests)
func (r *CustomerRepository) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.customers = make(map[string]*domain.Customer)
	r.byEmail = make(map[string]string)
	r.counter = 0
}