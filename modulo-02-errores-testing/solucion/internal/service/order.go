package service

import (
	"context"
	"fmt"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/errors"
	"orderprocessing/internal/repository"
	"orderprocessing/pkg/logger"
)

type OrderService struct {
	orderRepo      repository.OrderRepository
	customerRepo   repository.CustomerRepository
	productRepo    repository.ProductRepository
	inventoryService *InventoryService
	paymentService  *PaymentService
	notificationService *NotificationService
	logger         logger.Logger
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	customerRepo repository.CustomerRepository,
	productRepo repository.ProductRepository,
	inventoryService *InventoryService,
	paymentService *PaymentService,
	notificationService *NotificationService,
	logger logger.Logger,
) *OrderService {
	return &OrderService{
		orderRepo:      orderRepo,
		customerRepo:   customerRepo,
		productRepo:    productRepo,
		inventoryService: inventoryService,
		paymentService: paymentService,
		notificationService: notificationService,
		logger:         logger,
	}
}

// CreateOrder crea una nueva orden
func (s *OrderService) CreateOrder(ctx context.Context, order *domain.Order) error {
	// Validar orden
	if err := order.Validate(); err != nil {
		return fmt.Errorf("order validation failed: %w", err)
	}
	
	// Verificar que el cliente existe
	customer, err := s.customerRepo.GetByID(ctx, order.CustomerID)
	if err != nil {
		if errors.Is(err, errors.ErrCustomerNotFound) {
			return errors.NewBusinessError(
				"CUSTOMER_NOT_FOUND",
				"customer does not exist",
				err,
			).WithDetails("customer_id", order.CustomerID)
		}
		return fmt.Errorf("failed to get customer: %w", err)
	}
	
	// Verificar que todos los productos existen y obtener precios actuales
	productIDs := make([]string, len(order.Items))
	for i, item := range order.Items {
		productIDs[i] = item.ProductID
	}
	
	products, err := s.productRepo.GetByIDs(ctx, productIDs)
	if err != nil {
		return fmt.Errorf("failed to get products: %w", err)
	}
	
	// Crear mapa de productos para búsqueda rápida
	productMap := make(map[string]*domain.Product)
	for _, p := range products {
		productMap[p.ID] = p
	}
	
	// Actualizar precios y validar productos
	for i, item := range order.Items {
		product, exists := productMap[item.ProductID]
		if !exists {
			return errors.NewBusinessError(
				"PRODUCT_NOT_FOUND",
				"product does not exist",
				errors.ErrProductNotFound,
			).WithDetails("product_id", item.ProductID)
		}
		
		// Usar el precio actual del producto
		order.Items[i].Price = product.Price
	}
	
	// Calcular total
	order.CalculateTotal()
	
	// Verificar crédito del cliente
	if !customer.CanAfford(order.Total) {
		return errors.NewBusinessError(
			"INSUFFICIENT_CREDIT",
			"customer does not have enough credit",
			errors.ErrCreditLimitExceeded,
		).WithDetails("required", order.Total).
			WithDetails("available", customer.AvailableCredit())
	}
	
	// Crear la orden
	order.Status = domain.OrderStatusPending
	if err := s.orderRepo.Create(ctx, order); err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}
	
	s.logger.Info("order created", 
		"order_id", order.ID,
		"customer_id", order.CustomerID,
		"total", order.Total,
	)
	
	return nil
}

// ProcessOrder procesa una orden pendiente
func (s *OrderService) ProcessOrder(ctx context.Context, orderID string) error {
	// Obtener orden
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to get order: %w", err)
	}
	
	// Marcar como procesando
	if err := order.Process(); err != nil {
		return err
	}
	
	// Actualizar estado en la base de datos
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	
	// Obtener cliente
	customer, err := s.customerRepo.GetByID(ctx, order.CustomerID)
	if err != nil {
		s.failOrder(ctx, order, "customer not found")
		return fmt.Errorf("failed to get customer: %w", err)
	}
	
	// Reservar inventario
	if err := s.inventoryService.ReserveStock(ctx, order); err != nil {
		s.failOrder(ctx, order, "stock reservation failed")
		return fmt.Errorf("failed to reserve stock: %w", err)
	}
	
	// Procesar pago
	if err := s.paymentService.ProcessPayment(ctx, order, customer); err != nil {
		// Rollback: liberar inventario
		s.inventoryService.ReleaseStock(ctx, order)
		s.failOrder(ctx, order, "payment failed")
		return fmt.Errorf("failed to process payment: %w", err)
	}
	
	// Completar orden
	if err := order.Complete(); err != nil {
		return err
	}
	
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return fmt.Errorf("failed to complete order: %w", err)
	}
	
	// Enviar notificación
	s.notificationService.NotifyOrderCompleted(ctx, order, customer)
	
	s.logger.Info("order processed successfully",
		"order_id", order.ID,
		"customer_id", order.CustomerID,
	)
	
	return nil
}

// CancelOrder cancela una orden
func (s *OrderService) CancelOrder(ctx context.Context, orderID string, reason string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to get order: %w", err)
	}
	
	if err := order.Cancel(); err != nil {
		return err
	}
	
	// Si la orden estaba procesando, hacer rollback
	if order.Status == domain.OrderStatusProcessing {
		// Liberar inventario
		if err := s.inventoryService.ReleaseStock(ctx, order); err != nil {
			s.logger.Error("failed to release stock on cancel", 
				"order_id", order.ID,
				"error", err,
			)
		}
		
		// Reembolsar pago si ya se procesó
		customer, _ := s.customerRepo.GetByID(ctx, order.CustomerID)
		if customer != nil {
			if err := s.paymentService.RefundPayment(ctx, order, customer); err != nil {
				s.logger.Error("failed to refund payment on cancel",
					"order_id", order.ID,
					"error", err,
				)
			}
		}
	}
	
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}
	
	s.logger.Info("order cancelled",
		"order_id", order.ID,
		"reason", reason,
	)
	
	return nil
}

// GetOrder obtiene una orden por ID
func (s *OrderService) GetOrder(ctx context.Context, orderID string) (*domain.Order, error) {
	return s.orderRepo.GetByID(ctx, orderID)
}

// ListCustomerOrders lista las órdenes de un cliente
func (s *OrderService) ListCustomerOrders(ctx context.Context, customerID string) ([]*domain.Order, error) {
	return s.orderRepo.ListByCustomerID(ctx, customerID)
}

// failOrder marca una orden como fallida
func (s *OrderService) failOrder(ctx context.Context, order *domain.Order, reason string) {
	if err := order.Fail(reason); err != nil {
		s.logger.Error("failed to mark order as failed",
			"order_id", order.ID,
			"error", err,
		)
		return
	}
	
	if err := s.orderRepo.Update(ctx, order); err != nil {
		s.logger.Error("failed to update failed order",
			"order_id", order.ID,
			"error", err,
		)
	}
}