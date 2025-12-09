package main

import (
	"context"
	"fmt"
	"log"
	"orderprocessing/internal/domain"
	"orderprocessing/internal/repository/memory"
	"orderprocessing/internal/service"
	"orderprocessing/pkg/logger"
	"time"
)

func main() {
	// Inicializar logger
	appLogger := logger.NewSimpleLogger("OrderProcessing")
	
	// Inicializar repositorios
	orderRepo := memory.NewOrderRepository()
	customerRepo := memory.NewCustomerRepository()
	productRepo := memory.NewProductRepository()
	
	// Inicializar servicios
	inventoryService := service.NewInventoryService(productRepo, appLogger)
	paymentService := service.NewPaymentService(customerRepo, appLogger)
	notificationService := service.NewNotificationService(appLogger)
	
	orderService := service.NewOrderService(
		orderRepo,
		customerRepo,
		productRepo,
		inventoryService,
		paymentService,
		notificationService,
		appLogger,
	)
	
	// Demostración del sistema
	ctx := context.Background()
	
	fmt.Println("=== Sistema de Procesamiento de Órdenes ===")
	fmt.Println()
	
	// Crear datos de prueba
	if err := seedData(ctx, customerRepo, productRepo); err != nil {
		log.Fatal("Failed to seed data:", err)
	}
	
	// Escenario 1: Orden exitosa
	fmt.Println("1. Creando orden exitosa...")
	order1 := &domain.Order{
		CustomerID: "CUST-1",
		Items: []domain.OrderItem{
			{ProductID: "PROD-1", Quantity: 2},
			{ProductID: "PROD-2", Quantity: 1},
		},
	}
	
	if err := orderService.CreateOrder(ctx, order1); err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Orden creada: %s (Total: $%.2f)\n", order1.ID, order1.Total)
		
		// Procesar la orden
		fmt.Println("   Procesando orden...")
		if err := orderService.ProcessOrder(ctx, order1.ID); err != nil {
			fmt.Printf("   ❌ Error procesando: %v\n", err)
		} else {
			fmt.Println("   ✅ Orden procesada exitosamente")
		}
	}
	
	fmt.Println()
	
	// Escenario 2: Orden con stock insuficiente
	fmt.Println("2. Intentando orden con stock insuficiente...")
	order2 := &domain.Order{
		CustomerID: "CUST-1",
		Items: []domain.OrderItem{
			{ProductID: "PROD-1", Quantity: 100}, // Más del stock disponible
		},
	}
	
	if err := orderService.CreateOrder(ctx, order2); err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Orden creada: %s\n", order2.ID)
		
		if err := orderService.ProcessOrder(ctx, order2.ID); err != nil {
			fmt.Printf("   ❌ Error esperado: %v\n", err)
		}
	}
	
	fmt.Println()
	
	// Escenario 3: Orden que excede límite de crédito
	fmt.Println("3. Intentando orden que excede límite de crédito...")
	order3 := &domain.Order{
		CustomerID: "CUST-1",
		Items: []domain.OrderItem{
			{ProductID: "PROD-3", Quantity: 5}, // 5 * $299.99 = $1499.95
		},
	}
	
	if err := orderService.CreateOrder(ctx, order3); err != nil {
		fmt.Printf("   ❌ Error esperado: %v\n", err)
	}
	
	fmt.Println()
	
	// Escenario 4: Cancelar orden
	fmt.Println("4. Cancelando orden pendiente...")
	order4 := &domain.Order{
		CustomerID: "CUST-2",
		Items: []domain.OrderItem{
			{ProductID: "PROD-2", Quantity: 1},
		},
	}
	
	if err := orderService.CreateOrder(ctx, order4); err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Orden creada: %s\n", order4.ID)
		
		if err := orderService.CancelOrder(ctx, order4.ID, "Customer request"); err != nil {
			fmt.Printf("   ❌ Error: %v\n", err)
		} else {
			fmt.Println("   ✅ Orden cancelada exitosamente")
		}
	}
	
	fmt.Println()
	
	// Mostrar estadísticas
	fmt.Println("=== Estadísticas ===")
	showStatistics(ctx, orderService, customerRepo, productRepo)
}

func seedData(ctx context.Context, customerRepo *memory.CustomerRepository, productRepo *memory.ProductRepository) error {
	// Crear clientes
	customers := []*domain.Customer{
		{
			ID:          "CUST-1",
			Name:        "John Doe",
			Email:       "john@example.com",
			CreditLimit: 1000,
			CreditUsed:  0,
			Active:      true,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "CUST-2",
			Name:        "Jane Smith",
			Email:       "jane@example.com",
			CreditLimit: 2000,
			CreditUsed:  0,
			Active:      true,
			CreatedAt:   time.Now(),
		},
	}
	
	for _, c := range customers {
		if err := customerRepo.Create(ctx, c); err != nil {
			return err
		}
	}
	
	// Crear productos
	products := []*domain.Product{
		{
			ID:          "PROD-1",
			Name:        "Laptop",
			Description: "High-performance laptop",
			Price:       999.99,
			Stock:       10,
			Active:      true,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "PROD-2",
			Name:        "Mouse",
			Description: "Wireless mouse",
			Price:       29.99,
			Stock:       50,
			Active:      true,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "PROD-3",
			Name:        "Monitor",
			Description: "4K Monitor",
			Price:       299.99,
			Stock:       5,
			Active:      true,
			CreatedAt:   time.Now(),
		},
	}
	
	for _, p := range products {
		if err := productRepo.Create(ctx, p); err != nil {
			return err
		}
	}
	
	return nil
}

func showStatistics(ctx context.Context, orderService *service.OrderService, customerRepo *memory.CustomerRepository, productRepo *memory.ProductRepository) {
	// Mostrar órdenes por cliente
	customer1Orders, _ := orderService.ListCustomerOrders(ctx, "CUST-1")
	customer2Orders, _ := orderService.ListCustomerOrders(ctx, "CUST-2")
	
	fmt.Printf("Órdenes Cliente 1: %d\n", len(customer1Orders))
	fmt.Printf("Órdenes Cliente 2: %d\n", len(customer2Orders))
	
	// Mostrar stock de productos
	products, _ := productRepo.ListActive(ctx)
	fmt.Println("\nStock de productos:")
	for _, p := range products {
		fmt.Printf("- %s: %d unidades\n", p.Name, p.Stock)
	}
	
	// Mostrar crédito usado por clientes
	customer1, _ := customerRepo.GetByID(ctx, "CUST-1")
	customer2, _ := customerRepo.GetByID(ctx, "CUST-2")
	
	fmt.Println("\nCrédito usado:")
	fmt.Printf("- %s: $%.2f de $%.2f\n", customer1.Name, customer1.CreditUsed, customer1.CreditLimit)
	fmt.Printf("- %s: $%.2f de $%.2f\n", customer2.Name, customer2.CreditUsed, customer2.CreditLimit)
}