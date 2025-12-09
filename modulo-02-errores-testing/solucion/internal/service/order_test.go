package service

import (
	"context"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/errors"
	"orderprocessing/internal/repository/memory"
	"orderprocessing/pkg/logger"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestServices(t *testing.T) (*OrderService, *memory.OrderRepository, *memory.CustomerRepository, *memory.ProductRepository) {
	orderRepo := memory.NewOrderRepository()
	customerRepo := memory.NewCustomerRepository()
	productRepo := memory.NewProductRepository()
	
	log := logger.NewNoOpLogger()
	
	inventoryService := NewInventoryService(productRepo, log)
	paymentService := NewPaymentService(customerRepo, log)
	notificationService := NewNotificationService(log)
	
	orderService := NewOrderService(
		orderRepo,
		customerRepo,
		productRepo,
		inventoryService,
		paymentService,
		notificationService,
		log,
	)
	
	return orderService, orderRepo, customerRepo, productRepo
}

func createTestCustomer(t *testing.T, repo *memory.CustomerRepository) *domain.Customer {
	customer := &domain.Customer{
		Name:        "John Doe",
		Email:       "john@example.com",
		CreditLimit: 1000,
		CreditUsed:  0,
		Active:      true,
	}
	
	err := repo.Create(context.Background(), customer)
	require.NoError(t, err)
	
	return customer
}

func createTestProduct(t *testing.T, repo *memory.ProductRepository, price float64, stock int) *domain.Product {
	product := &domain.Product{
		Name:   "Test Product",
		Price:  price,
		Stock:  stock,
		Active: true,
	}
	
	err := repo.Create(context.Background(), product)
	require.NoError(t, err)
	
	return product
}

func TestOrderService_CreateOrder(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*testing.T, *memory.CustomerRepository, *memory.ProductRepository) (*domain.Order, string, string)
		wantErr bool
		errType error
	}{
		{
			name: "successful order creation",
			setup: func(t *testing.T, custRepo *memory.CustomerRepository, prodRepo *memory.ProductRepository) (*domain.Order, string, string) {
				customer := createTestCustomer(t, custRepo)
				product := createTestProduct(t, prodRepo, 100, 10)
				
				order := &domain.Order{
					CustomerID: customer.ID,
					Items: []domain.OrderItem{
						{ProductID: product.ID, Quantity: 2},
					},
				}
				
				return order, customer.ID, product.ID
			},
			wantErr: false,
		},
		{
			name: "order with invalid customer",
			setup: func(t *testing.T, custRepo *memory.CustomerRepository, prodRepo *memory.ProductRepository) (*domain.Order, string, string) {
				product := createTestProduct(t, prodRepo, 100, 10)
				
				order := &domain.Order{
					CustomerID: "invalid-customer-id",
					Items: []domain.OrderItem{
						{ProductID: product.ID, Quantity: 2},
					},
				}
				
				return order, "", product.ID
			},
			wantErr: true,
		},
		{
			name: "order exceeding credit limit",
			setup: func(t *testing.T, custRepo *memory.CustomerRepository, prodRepo *memory.ProductRepository) (*domain.Order, string, string) {
				customer := createTestCustomer(t, custRepo)
				customer.CreditLimit = 100 // Set low limit
				custRepo.Update(context.Background(), customer)
				
				product := createTestProduct(t, prodRepo, 200, 10) // Price exceeds limit
				
				order := &domain.Order{
					CustomerID: customer.ID,
					Items: []domain.OrderItem{
						{ProductID: product.ID, Quantity: 1},
					},
				}
				
				return order, customer.ID, product.ID
			},
			wantErr: true,
		},
		{
			name: "order with invalid product",
			setup: func(t *testing.T, custRepo *memory.CustomerRepository, prodRepo *memory.ProductRepository) (*domain.Order, string, string) {
				customer := createTestCustomer(t, custRepo)
				
				order := &domain.Order{
					CustomerID: customer.ID,
					Items: []domain.OrderItem{
						{ProductID: "invalid-product-id", Quantity: 1},
					},
				}
				
				return order, customer.ID, ""
			},
			wantErr: true,
		},
		{
			name: "order with no items",
			setup: func(t *testing.T, custRepo *memory.CustomerRepository, prodRepo *memory.ProductRepository) (*domain.Order, string, string) {
				customer := createTestCustomer(t, custRepo)
				
				order := &domain.Order{
					CustomerID: customer.ID,
					Items:      []domain.OrderItem{},
				}
				
				return order, customer.ID, ""
			},
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _, custRepo, prodRepo := setupTestServices(t)
			order, _, _ := tt.setup(t, custRepo, prodRepo)
			
			err := service.CreateOrder(context.Background(), order)
			
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.ErrorIs(t, err, tt.errType)
				}
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, order.ID)
				assert.Equal(t, domain.OrderStatusPending, order.Status)
				assert.Greater(t, order.Total, 0.0)
			}
		})
	}
}

func TestOrderService_ProcessOrder(t *testing.T) {
	ctx := context.Background()
	
	t.Run("successful order processing", func(t *testing.T) {
		service, orderRepo, custRepo, prodRepo := setupTestServices(t)
		
		// Setup
		customer := createTestCustomer(t, custRepo)
		product := createTestProduct(t, prodRepo, 100, 10)
		
		order := &domain.Order{
			CustomerID: customer.ID,
			Items: []domain.OrderItem{
				{ProductID: product.ID, Quantity: 2, Price: product.Price},
			},
		}
		order.CalculateTotal()
		
		err := service.CreateOrder(ctx, order)
		require.NoError(t, err)
		
		// Process order
		err = service.ProcessOrder(ctx, order.ID)
		require.NoError(t, err)
		
		// Verify order status
		processedOrder, err := orderRepo.GetByID(ctx, order.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.OrderStatusCompleted, processedOrder.Status)
		
		// Verify inventory was updated
		updatedProduct, err := prodRepo.GetByID(ctx, product.ID)
		require.NoError(t, err)
		assert.Equal(t, 8, updatedProduct.Stock) // 10 - 2
		
		// Verify customer credit was used
		updatedCustomer, err := custRepo.GetByID(ctx, customer.ID)
		require.NoError(t, err)
		assert.Equal(t, 200.0, updatedCustomer.CreditUsed) // 2 * 100
	})
	
	t.Run("process non-existent order", func(t *testing.T) {
		service, _, _, _ := setupTestServices(t)
		
		err := service.ProcessOrder(ctx, "non-existent-id")
		assert.Error(t, err)
	})
	
	t.Run("process already processed order", func(t *testing.T) {
		service, orderRepo, custRepo, prodRepo := setupTestServices(t)
		
		// Setup
		customer := createTestCustomer(t, custRepo)
		product := createTestProduct(t, prodRepo, 100, 10)
		
		order := &domain.Order{
			CustomerID: customer.ID,
			Items: []domain.OrderItem{
				{ProductID: product.ID, Quantity: 2, Price: product.Price},
			},
			Status: domain.OrderStatusCompleted, // Already completed
		}
		order.CalculateTotal()
		
		err := orderRepo.Create(ctx, order)
		require.NoError(t, err)
		
		// Try to process
		err = service.ProcessOrder(ctx, order.ID)
		assert.Error(t, err)
		assert.True(t, errors.IsBusinessError(err))
	})
	
	t.Run("insufficient stock", func(t *testing.T) {
		service, _, custRepo, prodRepo := setupTestServices(t)
		
		// Setup
		customer := createTestCustomer(t, custRepo)
		product := createTestProduct(t, prodRepo, 100, 1) // Only 1 in stock
		
		order := &domain.Order{
			CustomerID: customer.ID,
			Items: []domain.OrderItem{
				{ProductID: product.ID, Quantity: 5}, // Request 5
			},
		}
		
		err := service.CreateOrder(ctx, order)
		require.NoError(t, err)
		
		// Try to process
		err = service.ProcessOrder(ctx, order.ID)
		assert.Error(t, err)
		
		// Verify order status is failed
		failedOrder, _ := service.GetOrder(ctx, order.ID)
		assert.Equal(t, domain.OrderStatusFailed, failedOrder.Status)
	})
}

func TestOrderService_CancelOrder(t *testing.T) {
	ctx := context.Background()
	
	t.Run("cancel pending order", func(t *testing.T) {
		service, _, custRepo, prodRepo := setupTestServices(t)
		
		// Setup
		customer := createTestCustomer(t, custRepo)
		product := createTestProduct(t, prodRepo, 100, 10)
		
		order := &domain.Order{
			CustomerID: customer.ID,
			Items: []domain.OrderItem{
				{ProductID: product.ID, Quantity: 2},
			},
		}
		
		err := service.CreateOrder(ctx, order)
		require.NoError(t, err)
		
		// Cancel order
		err = service.CancelOrder(ctx, order.ID, "customer request")
		require.NoError(t, err)
		
		// Verify order status
		cancelledOrder, err := service.GetOrder(ctx, order.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.OrderStatusCancelled, cancelledOrder.Status)
	})
	
	t.Run("cancel completed order fails", func(t *testing.T) {
		service, orderRepo, custRepo, prodRepo := setupTestServices(t)
		
		// Setup completed order
		customer := createTestCustomer(t, custRepo)
		product := createTestProduct(t, prodRepo, 100, 10)
		
		order := &domain.Order{
			CustomerID: customer.ID,
			Items: []domain.OrderItem{
				{ProductID: product.ID, Quantity: 2},
			},
			Status: domain.OrderStatusCompleted,
		}
		
		err := orderRepo.Create(ctx, order)
		require.NoError(t, err)
		
		// Try to cancel
		err = service.CancelOrder(ctx, order.ID, "test")
		assert.Error(t, err)
	})
}