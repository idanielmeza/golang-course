package service

import (
	"context"
	"fmt"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/errors"
	"orderprocessing/internal/repository"
	"orderprocessing/pkg/logger"
	"sync"
)

type InventoryService struct {
	productRepo repository.ProductRepository
	logger      logger.Logger
	mu          sync.Mutex // Para operaciones críticas de inventario
}

func NewInventoryService(productRepo repository.ProductRepository, logger logger.Logger) *InventoryService {
	return &InventoryService{
		productRepo: productRepo,
		logger:      logger,
	}
}

// ReserveStock reserva el stock para una orden
func (s *InventoryService) ReserveStock(ctx context.Context, order *domain.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Obtener todos los productos de la orden
	productIDs := make([]string, len(order.Items))
	for i, item := range order.Items {
		productIDs[i] = item.ProductID
	}
	
	products, err := s.productRepo.GetByIDs(ctx, productIDs)
	if err != nil {
		return fmt.Errorf("failed to get products: %w", err)
	}
	
	// Crear mapa para búsqueda rápida
	productMap := make(map[string]*domain.Product)
	for _, p := range products {
		productMap[p.ID] = p
	}
	
	// Verificar disponibilidad de todos los productos antes de reservar
	for _, item := range order.Items {
		product, exists := productMap[item.ProductID]
		if !exists {
			return errors.NewBusinessError(
				"PRODUCT_NOT_FOUND",
				"product not found for reservation",
				errors.ErrProductNotFound,
			).WithDetails("product_id", item.ProductID)
		}
		
		if !product.HasStock(item.Quantity) {
			return &errors.StockError{
				ProductID: product.ID,
				Requested: item.Quantity,
				Available: product.Stock,
			}
		}
	}
	
	// Reservar stock de cada producto
	var reserved []struct {
		product  *domain.Product
		quantity int
	}
	
	for _, item := range order.Items {
		product := productMap[item.ProductID]
		
		if err := product.ReserveStock(item.Quantity); err != nil {
			// Rollback: liberar stock ya reservado
			s.rollbackReservations(ctx, reserved)
			return fmt.Errorf("failed to reserve stock for product %s: %w", item.ProductID, err)
		}
		
		// Actualizar en repositorio
		if err := s.productRepo.Update(ctx, product); err != nil {
			// Rollback en memoria y base de datos
			product.ReleaseStock(item.Quantity)
			s.rollbackReservations(ctx, reserved)
			return fmt.Errorf("failed to update product stock: %w", err)
		}
		
		reserved = append(reserved, struct {
			product  *domain.Product
			quantity int
		}{product, item.Quantity})
		
		s.logger.Info("stock reserved",
			"product_id", product.ID,
			"quantity", item.Quantity,
			"remaining", product.Stock,
		)
	}
	
	return nil
}

// ReleaseStock libera el stock de una orden
func (s *InventoryService) ReleaseStock(ctx context.Context, order *domain.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	var errs []error
	
	for _, item := range order.Items {
		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to get product %s: %w", item.ProductID, err))
			continue
		}
		
		if err := product.ReleaseStock(item.Quantity); err != nil {
			errs = append(errs, fmt.Errorf("failed to release stock for %s: %w", item.ProductID, err))
			continue
		}
		
		if err := s.productRepo.Update(ctx, product); err != nil {
			errs = append(errs, fmt.Errorf("failed to update product %s: %w", item.ProductID, err))
			continue
		}
		
		s.logger.Info("stock released",
			"product_id", product.ID,
			"quantity", item.Quantity,
			"new_stock", product.Stock,
		)
	}
	
	if len(errs) > 0 {
		return fmt.Errorf("failed to release some stock items: %v", errs)
	}
	
	return nil
}

// CheckStock verifica la disponibilidad de stock sin reservar
func (s *InventoryService) CheckStock(ctx context.Context, productID string, quantity int) (bool, error) {
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return false, fmt.Errorf("failed to get product: %w", err)
	}
	
	return product.HasStock(quantity), nil
}

// rollbackReservations revierte las reservas ya hechas
func (s *InventoryService) rollbackReservations(ctx context.Context, reserved []struct {
	product  *domain.Product
	quantity int
}) {
	for _, r := range reserved {
		r.product.ReleaseStock(r.quantity)
		if err := s.productRepo.Update(ctx, r.product); err != nil {
			s.logger.Error("failed to rollback stock reservation",
				"product_id", r.product.ID,
				"error", err,
			)
		}
	}
}