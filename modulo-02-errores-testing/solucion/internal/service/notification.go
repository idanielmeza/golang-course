package service

import (
	"context"
	"fmt"
	"orderprocessing/internal/domain"
	"orderprocessing/pkg/logger"
)

type NotificationService struct {
	logger logger.Logger
	// Canal para testing
	notifications chan Notification
}

type Notification struct {
	Type      string
	Recipient string
	Subject   string
	Body      string
	OrderID   string
}

func NewNotificationService(logger logger.Logger) *NotificationService {
	return &NotificationService{
		logger:        logger,
		notifications: make(chan Notification, 100), // Buffer para testing
	}
}

// GetNotificationChannel retorna el canal de notificaciones (para testing)
func (s *NotificationService) GetNotificationChannel() <-chan Notification {
	return s.notifications
}

// NotifyOrderCreated notifica que una orden fue creada
func (s *NotificationService) NotifyOrderCreated(ctx context.Context, order *domain.Order, customer *domain.Customer) {
	notification := Notification{
		Type:      "order_created",
		Recipient: customer.Email,
		Subject:   fmt.Sprintf("Order %s Created", order.ID),
		Body:      fmt.Sprintf("Your order %s has been created successfully. Total: $%.2f", order.ID, order.Total),
		OrderID:   order.ID,
	}
	
	s.send(notification)
}

// NotifyOrderCompleted notifica que una orden fue completada
func (s *NotificationService) NotifyOrderCompleted(ctx context.Context, order *domain.Order, customer *domain.Customer) {
	notification := Notification{
		Type:      "order_completed",
		Recipient: customer.Email,
		Subject:   fmt.Sprintf("Order %s Completed", order.ID),
		Body:      fmt.Sprintf("Your order %s has been completed successfully. Thank you for your purchase!", order.ID),
		OrderID:   order.ID,
	}
	
	s.send(notification)
}

// NotifyOrderFailed notifica que una orden falló
func (s *NotificationService) NotifyOrderFailed(ctx context.Context, order *domain.Order, customer *domain.Customer, reason string) {
	notification := Notification{
		Type:      "order_failed",
		Recipient: customer.Email,
		Subject:   fmt.Sprintf("Order %s Failed", order.ID),
		Body:      fmt.Sprintf("Your order %s could not be processed. Reason: %s", order.ID, reason),
		OrderID:   order.ID,
	}
	
	s.send(notification)
}

// NotifyOrderCancelled notifica que una orden fue cancelada
func (s *NotificationService) NotifyOrderCancelled(ctx context.Context, order *domain.Order, customer *domain.Customer) {
	notification := Notification{
		Type:      "order_cancelled",
		Recipient: customer.Email,
		Subject:   fmt.Sprintf("Order %s Cancelled", order.ID),
		Body:      fmt.Sprintf("Your order %s has been cancelled. If you made a payment, it will be refunded.", order.ID),
		OrderID:   order.ID,
	}
	
	s.send(notification)
}

// NotifyLowStock notifica cuando el stock está bajo
func (s *NotificationService) NotifyLowStock(ctx context.Context, product *domain.Product) {
	notification := Notification{
		Type:      "low_stock",
		Recipient: "inventory@company.com",
		Subject:   fmt.Sprintf("Low Stock Alert: %s", product.Name),
		Body:      fmt.Sprintf("Product %s (ID: %s) has low stock. Current stock: %d", product.Name, product.ID, product.Stock),
		OrderID:   "", // No hay orden asociada
	}
	
	s.send(notification)
}

// send envía una notificación (simulado)
func (s *NotificationService) send(notification Notification) {
	// En producción aquí iría la integración con el servicio de email/SMS
	s.logger.Info("notification sent",
		"type", notification.Type,
		"recipient", notification.Recipient,
		"subject", notification.Subject,
	)
	
	// Enviar al canal para testing
	select {
	case s.notifications <- notification:
		// Enviado exitosamente
	default:
		// Canal lleno, ignorar (solo para testing)
	}
}