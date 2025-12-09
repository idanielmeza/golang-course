package domain

import (
	"orderprocessing/internal/errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestOrder_Validate(t *testing.T) {
	tests := []struct {
		name    string
		order   *Order
		wantErr bool
	}{
		{
			name: "valid order",
			order: &Order{
				CustomerID: "CUST-123",
				Items: []OrderItem{
					{ProductID: "PROD-1", Quantity: 2, Price: 10.50},
				},
			},
			wantErr: false,
		},
		{
			name: "missing customer ID",
			order: &Order{
				CustomerID: "",
				Items: []OrderItem{
					{ProductID: "PROD-1", Quantity: 2, Price: 10.50},
				},
			},
			wantErr: true,
		},
		{
			name: "no items",
			order: &Order{
				CustomerID: "CUST-123",
				Items:      []OrderItem{},
			},
			wantErr: true,
		},
		{
			name: "item with zero quantity",
			order: &Order{
				CustomerID: "CUST-123",
				Items: []OrderItem{
					{ProductID: "PROD-1", Quantity: 0, Price: 10.50},
				},
			},
			wantErr: true,
		},
		{
			name: "item with negative price",
			order: &Order{
				CustomerID: "CUST-123",
				Items: []OrderItem{
					{ProductID: "PROD-1", Quantity: 1, Price: -10.50},
				},
			},
			wantErr: true,
		},
		{
			name: "item without product ID",
			order: &Order{
				CustomerID: "CUST-123",
				Items: []OrderItem{
					{ProductID: "", Quantity: 1, Price: 10.50},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.True(t, errors.IsValidationError(err))
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestOrder_CalculateTotal(t *testing.T) {
	tests := []struct {
		name     string
		items    []OrderItem
		expected float64
	}{
		{
			name: "single item",
			items: []OrderItem{
				{ProductID: "PROD-1", Quantity: 2, Price: 10.50},
			},
			expected: 21.00,
		},
		{
			name: "multiple items",
			items: []OrderItem{
				{ProductID: "PROD-1", Quantity: 2, Price: 10.50},
				{ProductID: "PROD-2", Quantity: 3, Price: 5.00},
				{ProductID: "PROD-3", Quantity: 1, Price: 100.00},
			},
			expected: 136.00,
		},
		{
			name:     "no items",
			items:    []OrderItem{},
			expected: 0.00,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := &Order{Items: tt.items}
			order.CalculateTotal()
			
			assert.Equal(t, tt.expected, order.Total)
			
			// Verify subtotals
			for _, item := range order.Items {
				expectedSubtotal := item.Price * float64(item.Quantity)
				assert.Equal(t, expectedSubtotal, item.Subtotal)
			}
		})
	}
}

func TestOrder_StateTransitions(t *testing.T) {
	t.Run("process pending order", func(t *testing.T) {
		order := &Order{Status: OrderStatusPending}
		
		err := order.Process()
		assert.NoError(t, err)
		assert.Equal(t, OrderStatusProcessing, order.Status)
		assert.False(t, order.UpdatedAt.IsZero())
	})
	
	t.Run("process non-pending order", func(t *testing.T) {
		order := &Order{Status: OrderStatusCompleted}
		
		err := order.Process()
		assert.Error(t, err)
		assert.True(t, errors.IsBusinessError(err))
		assert.Equal(t, OrderStatusCompleted, order.Status) // Status unchanged
	})
	
	t.Run("complete processing order", func(t *testing.T) {
		order := &Order{Status: OrderStatusProcessing}
		
		err := order.Complete()
		assert.NoError(t, err)
		assert.Equal(t, OrderStatusCompleted, order.Status)
	})
	
	t.Run("complete non-processing order", func(t *testing.T) {
		order := &Order{Status: OrderStatusPending}
		
		err := order.Complete()
		assert.Error(t, err)
		assert.Equal(t, OrderStatusPending, order.Status)
	})
	
	t.Run("cancel pending order", func(t *testing.T) {
		order := &Order{Status: OrderStatusPending}
		
		err := order.Cancel()
		assert.NoError(t, err)
		assert.Equal(t, OrderStatusCancelled, order.Status)
	})
	
	t.Run("cancel processing order", func(t *testing.T) {
		order := &Order{Status: OrderStatusProcessing}
		
		err := order.Cancel()
		assert.NoError(t, err)
		assert.Equal(t, OrderStatusCancelled, order.Status)
	})
	
	t.Run("cancel completed order", func(t *testing.T) {
		order := &Order{Status: OrderStatusCompleted}
		
		err := order.Cancel()
		assert.Error(t, err)
		assert.Equal(t, OrderStatusCompleted, order.Status)
	})
}

func BenchmarkOrder_CalculateTotal(b *testing.B) {
	// Setup order with multiple items
	order := &Order{
		Items: []OrderItem{
			{ProductID: "PROD-1", Quantity: 2, Price: 10.50},
			{ProductID: "PROD-2", Quantity: 3, Price: 5.00},
			{ProductID: "PROD-3", Quantity: 1, Price: 100.00},
			{ProductID: "PROD-4", Quantity: 5, Price: 25.00},
			{ProductID: "PROD-5", Quantity: 10, Price: 2.50},
		},
	}
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		order.CalculateTotal()
	}
}

func BenchmarkOrder_Validate(b *testing.B) {
	order := &Order{
		CustomerID: "CUST-123",
		Items: []OrderItem{
			{ProductID: "PROD-1", Quantity: 2, Price: 10.50},
			{ProductID: "PROD-2", Quantity: 3, Price: 5.00},
		},
	}
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_ = order.Validate()
	}
}