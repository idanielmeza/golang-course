# Ejercicio: Sistema de Procesamiento de Órdenes con Testing

## Objetivo
Crear un sistema de procesamiento de órdenes que demuestre manejo avanzado de errores y testing completo.

## Requisitos Funcionales

### 1. Modelo de Dominio
- `Order`: ID, CustomerID, Items, Total, Status, CreatedAt
- `OrderItem`: ProductID, Quantity, Price
- `Customer`: ID, Name, Email, CreditLimit
- `Product`: ID, Name, Price, Stock

### 2. Reglas de Negocio
- Los clientes tienen límite de crédito
- No se puede procesar una orden que exceda el límite de crédito
- Los productos tienen stock limitado
- Una orden puede tener estados: pending, processing, completed, failed, cancelled
- Las órdenes completadas no se pueden modificar

### 3. Servicios a Implementar
- `OrderService`: Crear, procesar y cancelar órdenes
- `InventoryService`: Verificar y actualizar stock
- `PaymentService`: Procesar pagos (simulado)
- `NotificationService`: Enviar notificaciones (simulado)

## Requisitos Técnicos

### 1. Manejo de Errores
- Implementar errores personalizados para cada tipo de falla
- Usar error wrapping para contexto adicional
- Implementar sentinel errors para casos comunes
- Manejo de errores concurrentes

### 2. Testing Completo
- Tests unitarios con coverage > 80%
- Table-driven tests para casos múltiples
- Mocks para dependencias externas
- Tests de integración separados
- Benchmarks para operaciones críticas

### 3. Patrones a Implementar
- Repository pattern con interfaces
- Dependency injection para testabilidad
- Error types con información contextual
- Logging estructurado de errores

## Estructura del Proyecto

```
ejercicio/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/
│   │   ├── order.go
│   │   ├── customer.go
│   │   └── product.go
│   ├── errors/
│   │   └── errors.go
│   ├── service/
│   │   ├── order.go
│   │   ├── inventory.go
│   │   ├── payment.go
│   │   └── notification.go
│   ├── repository/
│   │   ├── interfaces.go
│   │   └── memory/
│   │       ├── order.go
│   │       ├── customer.go
│   │       └── product.go
│   └── handler/
│       └── order.go
├── pkg/
│   └── logger/
│       └── logger.go
├── test/
│   ├── integration/
│   └── fixtures/
├── go.mod
├── go.sum
└── Makefile
```

## Errores a Implementar

```go
// Errores de dominio
var (
    ErrOrderNotFound       = errors.New("order not found")
    ErrCustomerNotFound    = errors.New("customer not found")
    ErrProductNotFound     = errors.New("product not found")
    ErrInsufficientStock   = errors.New("insufficient stock")
    ErrCreditLimitExceeded = errors.New("credit limit exceeded")
    ErrInvalidOrderStatus  = errors.New("invalid order status")
    ErrOrderAlreadyProcessed = errors.New("order already processed")
)

// Error personalizado con contexto
type BusinessError struct {
    Code    string
    Message string
    Details map[string]interface{}
}

// Error de validación con campos
type ValidationError struct {
    Fields map[string][]string
}
```

## Tests Requeridos

### 1. Unit Tests
- Test cada método de servicio
- Test de validaciones
- Test de transformaciones de estado
- Test de cálculos (totales, impuestos, etc.)

### 2. Integration Tests
- Test de flujo completo de orden
- Test de concurrencia
- Test de rollback en caso de error

### 3. Benchmarks
- Benchmark de procesamiento de órdenes
- Benchmark de validaciones
- Benchmark de cálculos

## Casos de Prueba Específicos

1. **Orden exitosa**: Cliente con crédito suficiente y productos en stock
2. **Falla por crédito**: Cliente sin crédito suficiente
3. **Falla por stock**: Producto sin stock suficiente
4. **Orden concurrente**: Múltiples órdenes del mismo producto
5. **Cancelación**: Cancelar orden en diferentes estados
6. **Rollback**: Falla en pago debe restaurar el stock

## Makefile Targets

```makefile
test:
	go test ./... -v

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

test-integration:
	go test ./test/integration/... -tags=integration

benchmark:
	go test -bench=. -benchmem ./...

lint:
	golangci-lint run

mock-gen:
	mockgen -source=internal/repository/interfaces.go -destination=internal/mocks/repository.go
```

## Ejemplo de Uso Esperado

```go
// Crear orden
order := &Order{
    CustomerID: "cust-123",
    Items: []OrderItem{
        {ProductID: "prod-1", Quantity: 2, Price: 100},
        {ProductID: "prod-2", Quantity: 1, Price: 50},
    },
}

// Procesar orden
err := orderService.ProcessOrder(ctx, order)
if err != nil {
    var bizErr *BusinessError
    if errors.As(err, &bizErr) {
        log.Printf("Business error: %s - %s", bizErr.Code, bizErr.Message)
    }
    
    if errors.Is(err, ErrCreditLimitExceeded) {
        // Manejar límite de crédito
    }
}
```

## Puntos Extra

1. Implementar circuit breaker para servicios externos
2. Agregar métricas de error (error rate, tipos de error)
3. Implementar retry con backoff exponencial
4. Agregar distributed tracing para debugging