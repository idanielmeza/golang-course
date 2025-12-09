package service

import (
	"context"
	"fmt"
	"math/rand"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/errors"
	"orderprocessing/internal/repository"
	"orderprocessing/pkg/logger"
	"time"
)

type PaymentService struct {
	customerRepo repository.CustomerRepository
	logger       logger.Logger
	// Simulación de tasa de fallo para testing
	failureRate float32
}

func NewPaymentService(customerRepo repository.CustomerRepository, logger logger.Logger) *PaymentService {
	return &PaymentService{
		customerRepo: customerRepo,
		logger:       logger,
		failureRate:  0.0, // Por defecto no falla
	}
}

// SetFailureRate configura la tasa de fallo (para testing)
func (s *PaymentService) SetFailureRate(rate float32) {
	s.failureRate = rate
}

// ProcessPayment procesa el pago de una orden
func (s *PaymentService) ProcessPayment(ctx context.Context, order *domain.Order, customer *domain.Customer) error {
	// Simular fallo aleatorio para testing
	if s.failureRate > 0 && rand.Float32() < s.failureRate {
		return errors.NewBusinessError(
			"PAYMENT_FAILED",
			"payment processing failed",
			errors.ErrPaymentFailed,
		).WithDetails("order_id", order.ID)
	}
	
	// Verificar crédito disponible
	if !customer.CanAfford(order.Total) {
		return &errors.CreditError{
			CustomerID:    customer.ID,
			OrderAmount:   order.Total,
			CreditLimit:   customer.CreditLimit,
			CurrentCredit: customer.CreditUsed,
		}
	}
	
	// Usar crédito
	if err := customer.UseCredit(order.Total); err != nil {
		return fmt.Errorf("failed to use credit: %w", err)
	}
	
	// Actualizar cliente en repositorio
	if err := s.customerRepo.Update(ctx, customer); err != nil {
		// Rollback del crédito
		customer.ReleaseCredit(order.Total)
		return fmt.Errorf("failed to update customer credit: %w", err)
	}
	
	// Simular procesamiento de pago (en producción aquí iría la integración con el gateway de pago)
	s.simulatePaymentProcessing()
	
	s.logger.Info("payment processed",
		"order_id", order.ID,
		"customer_id", customer.ID,
		"amount", order.Total,
		"remaining_credit", customer.AvailableCredit(),
	)
	
	return nil
}

// RefundPayment reembolsa el pago de una orden
func (s *PaymentService) RefundPayment(ctx context.Context, order *domain.Order, customer *domain.Customer) error {
	// Liberar crédito
	if err := customer.ReleaseCredit(order.Total); err != nil {
		return fmt.Errorf("failed to release credit: %w", err)
	}
	
	// Actualizar cliente
	if err := s.customerRepo.Update(ctx, customer); err != nil {
		// Rollback
		customer.UseCredit(order.Total)
		return fmt.Errorf("failed to update customer credit on refund: %w", err)
	}
	
	s.logger.Info("payment refunded",
		"order_id", order.ID,
		"customer_id", customer.ID,
		"amount", order.Total,
		"new_available_credit", customer.AvailableCredit(),
	)
	
	return nil
}

// simulatePaymentProcessing simula el tiempo de procesamiento de un pago
func (s *PaymentService) simulatePaymentProcessing() {
	// Simular latencia de procesamiento
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)+50))
}