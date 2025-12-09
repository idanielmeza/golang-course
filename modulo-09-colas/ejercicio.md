# Ejercicio: Sistema de Procesamiento de Pedidos Distribuido

## Objetivo
Crear un sistema completo de procesamiento de pedidos que utilice diferentes tecnologías de mensajería para manejar el flujo de trabajo de manera distribuida, resiliente y escalable.

## Arquitectura del Sistema

El sistema constará de múltiples microservicios comunicándose a través de colas:

1. **API Gateway**: Recibe pedidos y los publica
2. **Order Service**: Procesa y valida pedidos
3. **Inventory Service**: Gestiona inventario
4. **Payment Service**: Procesa pagos
5. **Shipping Service**: Gestiona envíos
6. **Notification Service**: Envía notificaciones
7. **Analytics Service**: Procesa eventos para analytics

## Requisitos Funcionales

### 1. Flujo de Pedidos
- Recepción de pedidos vía API REST
- Validación asíncrona de pedidos
- Reserva de inventario
- Procesamiento de pagos
- Generación de órdenes de envío
- Notificaciones en cada etapa

### 2. Patrones de Mensajería
- **Request-Reply**: Para validaciones síncronas
- **Pub/Sub**: Para eventos del sistema
- **Work Queue**: Para distribución de carga
- **Saga**: Para transacciones distribuidas
- **Dead Letter Queue**: Para mensajes fallidos

### 3. Resiliencia
- Retry con backoff exponencial
- Circuit breaker para servicios
- Timeouts configurables
- Manejo de mensajes duplicados
- Compensación en caso de fallo

### 4. Monitoreo
- Métricas de cada cola
- Trazabilidad de mensajes
- Alertas por acumulación
- Dashboard en tiempo real

## Requisitos Técnicos

### 1. Tecnologías de Mensajería
- **RabbitMQ**: Para work queues y routing
- **Kafka**: Para event streaming
- **Redis**: Para pub/sub y caching
- **NATS**: Para request-reply

### 2. Implementación
- Abstracción de mensajería
- Serialización con Protocol Buffers
- Context propagation
- Graceful shutdown

### 3. Testing
- Unit tests con mocks
- Integration tests con containers
- Load testing
- Chaos testing

## Estructura del Proyecto

```
ejercicio/
├── cmd/
│   ├── api-gateway/
│   ├── order-service/
│   ├── inventory-service/
│   ├── payment-service/
│   ├── shipping-service/
│   ├── notification-service/
│   └── analytics-service/
├── pkg/
│   ├── messaging/
│   │   ├── interface.go
│   │   ├── rabbitmq/
│   │   ├── kafka/
│   │   ├── redis/
│   │   └── nats/
│   ├── events/
│   │   ├── order.proto
│   │   ├── inventory.proto
│   │   └── payment.proto
│   ├── saga/
│   │   └── orchestrator.go
│   ├── monitoring/
│   │   └── metrics.go
│   └── tracing/
│       └── tracer.go
├── internal/
│   ├── models/
│   ├── handlers/
│   └── services/
├── docker-compose.yml
├── Makefile
└── README.md
```

## Definición de Mensajes (Protocol Buffers)

```protobuf
syntax = "proto3";

package events;

// Eventos de Order
message OrderCreated {
    string order_id = 1;
    string customer_id = 2;
    repeated OrderItem items = 3;
    double total = 4;
    int64 created_at = 5;
}

message OrderItem {
    string product_id = 1;
    int32 quantity = 2;
    double price = 3;
}

message OrderValidated {
    string order_id = 1;
    bool is_valid = 2;
    string reason = 3;
}

// Eventos de Inventory
message InventoryReserved {
    string order_id = 1;
    string reservation_id = 2;
    repeated ReservedItem items = 3;
}

message ReservedItem {
    string product_id = 1;
    int32 quantity = 2;
}

// Eventos de Payment
message PaymentProcessed {
    string order_id = 1;
    string payment_id = 2;
    double amount = 3;
    string status = 4;
    string method = 5;
}
```

## Implementación de Messaging Abstraction

```go
// Interface común para todos los brokers
type MessageBroker interface {
    Publish(ctx context.Context, topic string, message interface{}) error
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error
    Request(ctx context.Context, topic string, request interface{}, 
        reply interface{}, timeout time.Duration) error
    Close() error
}

type MessageHandler func(ctx context.Context, message Message) error

type Message struct {
    ID          string
    Topic       string
    Payload     []byte
    Headers     map[string]string
    Timestamp   time.Time
}

// Factory para crear brokers
type BrokerFactory struct {
    config Config
}

func (f *BrokerFactory) CreateBroker(brokerType string) (MessageBroker, error) {
    switch brokerType {
    case "rabbitmq":
        return NewRabbitMQBroker(f.config.RabbitMQ)
    case "kafka":
        return NewKafkaBroker(f.config.Kafka)
    case "redis":
        return NewRedisBroker(f.config.Redis)
    case "nats":
        return NewNATSBroker(f.config.NATS)
    default:
        return nil, fmt.Errorf("unknown broker type: %s", brokerType)
    }
}
```

## Saga Orchestrator

```go
type OrderSaga struct {
    orderService      OrderService
    inventoryService  InventoryService
    paymentService    PaymentService
    shippingService   ShippingService
    messageBroker     MessageBroker
}

func (s *OrderSaga) Execute(ctx context.Context, order *Order) error {
    // Step 1: Validate Order
    validation, err := s.validateOrder(ctx, order)
    if err != nil {
        return s.compensate(ctx, order, "validation_failed", err)
    }
    
    // Step 2: Reserve Inventory
    reservation, err := s.reserveInventory(ctx, order)
    if err != nil {
        return s.compensate(ctx, order, "inventory_failed", err)
    }
    
    // Step 3: Process Payment
    payment, err := s.processPayment(ctx, order)
    if err != nil {
        // Compensate inventory
        s.releaseInventory(ctx, reservation)
        return s.compensate(ctx, order, "payment_failed", err)
    }
    
    // Step 4: Create Shipping
    shipping, err := s.createShipping(ctx, order)
    if err != nil {
        // Compensate payment and inventory
        s.refundPayment(ctx, payment)
        s.releaseInventory(ctx, reservation)
        return s.compensate(ctx, order, "shipping_failed", err)
    }
    
    // Success - Publish completion event
    return s.publishOrderCompleted(ctx, order, shipping)
}
```

## Services Implementation

### Order Service

```go
type OrderService struct {
    broker     MessageBroker
    repository OrderRepository
    validator  OrderValidator
}

func (s *OrderService) Start(ctx context.Context) error {
    // Subscribe to order creation events
    return s.broker.Subscribe(ctx, "orders.created", s.handleOrderCreated)
}

func (s *OrderService) handleOrderCreated(ctx context.Context, msg Message) error {
    var event OrderCreated
    if err := proto.Unmarshal(msg.Payload, &event); err != nil {
        return fmt.Errorf("failed to unmarshal event: %w", err)
    }
    
    // Validate order
    order := s.mapEventToOrder(event)
    if err := s.validator.Validate(order); err != nil {
        return s.publishValidationFailed(ctx, order.ID, err)
    }
    
    // Save order
    if err := s.repository.Save(ctx, order); err != nil {
        return err
    }
    
    // Publish validation success
    return s.publishOrderValidated(ctx, order)
}
```

### Inventory Service con Circuit Breaker

```go
type InventoryService struct {
    broker        MessageBroker
    repository    InventoryRepository
    circuitBreaker *CircuitBreaker
}

func (s *InventoryService) handleReservationRequest(ctx context.Context, 
    msg Message) error {
    
    var request ReservationRequest
    if err := proto.Unmarshal(msg.Payload, &request); err != nil {
        return err
    }
    
    // Use circuit breaker for external calls
    var reservation *Reservation
    err := s.circuitBreaker.Call(func() error {
        var err error
        reservation, err = s.reserveItems(ctx, request)
        return err
    })
    
    if err != nil {
        return s.publishReservationFailed(ctx, request.OrderID, err)
    }
    
    return s.publishReservationSuccess(ctx, reservation)
}

func (s *InventoryService) reserveItems(ctx context.Context, 
    request ReservationRequest) (*Reservation, error) {
    
    // Start transaction
    tx, err := s.repository.BeginTx(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()
    
    reservation := &Reservation{
        ID:      uuid.New().String(),
        OrderID: request.OrderID,
        Items:   make([]ReservedItem, 0),
    }
    
    for _, item := range request.Items {
        // Check availability
        available, err := tx.GetAvailableQuantity(ctx, item.ProductID)
        if err != nil {
            return nil, err
        }
        
        if available < item.Quantity {
            return nil, ErrInsufficientStock
        }
        
        // Reserve
        if err := tx.Reserve(ctx, item.ProductID, item.Quantity); err != nil {
            return nil, err
        }
        
        reservation.Items = append(reservation.Items, ReservedItem{
            ProductID: item.ProductID,
            Quantity:  item.Quantity,
        })
    }
    
    // Save reservation
    if err := tx.SaveReservation(ctx, reservation); err != nil {
        return nil, err
    }
    
    return reservation, tx.Commit()
}
```

## Monitoring y Observability

```go
type MessageMetrics struct {
    messagesReceived   *prometheus.CounterVec
    messagesPublished  *prometheus.CounterVec
    messageProcessTime *prometheus.HistogramVec
    messageErrors      *prometheus.CounterVec
}

func NewMessageMetrics() *MessageMetrics {
    return &MessageMetrics{
        messagesReceived: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "messages_received_total",
                Help: "Total messages received",
            },
            []string{"topic", "service"},
        ),
        messagesPublished: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "messages_published_total",
                Help: "Total messages published",
            },
            []string{"topic", "service"},
        ),
        messageProcessTime: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name: "message_process_duration_seconds",
                Help: "Message processing duration",
            },
            []string{"topic", "service"},
        ),
        messageErrors: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "message_errors_total",
                Help: "Total message processing errors",
            },
            []string{"topic", "service", "error"},
        ),
    }
}

// Middleware para métricas
func (m *MessageMetrics) Middleware(service string) func(MessageHandler) MessageHandler {
    return func(next MessageHandler) MessageHandler {
        return func(ctx context.Context, msg Message) error {
            start := time.Now()
            
            m.messagesReceived.WithLabelValues(msg.Topic, service).Inc()
            
            err := next(ctx, msg)
            
            m.messageProcessTime.WithLabelValues(msg.Topic, service).
                Observe(time.Since(start).Seconds())
            
            if err != nil {
                m.messageErrors.WithLabelValues(msg.Topic, service, 
                    err.Error()).Inc()
            }
            
            return err
        }
    }
}
```

## Testing

### Integration Test con TestContainers

```go
func TestOrderSagaIntegration(t *testing.T) {
    ctx := context.Background()
    
    // Start containers
    rabbitmq, err := testcontainers.GenericContainer(ctx, 
        testcontainers.GenericContainerRequest{
            ContainerRequest: testcontainers.ContainerRequest{
                Image:        "rabbitmq:3-management",
                ExposedPorts: []string{"5672/tcp", "15672/tcp"},
                WaitingFor:   wait.ForListeningPort("5672/tcp"),
            },
            Started: true,
        })
    require.NoError(t, err)
    defer rabbitmq.Terminate(ctx)
    
    // Get connection details
    host, err := rabbitmq.Host(ctx)
    require.NoError(t, err)
    
    port, err := rabbitmq.MappedPort(ctx, "5672")
    require.NoError(t, err)
    
    // Create services
    broker, err := NewRabbitMQBroker(fmt.Sprintf("amqp://guest:guest@%s:%s/", 
        host, port.Port()))
    require.NoError(t, err)
    
    // Run saga
    saga := NewOrderSaga(broker)
    order := &Order{
        ID:         uuid.New().String(),
        CustomerID: "test-customer",
        Items: []OrderItem{
            {ProductID: "prod-1", Quantity: 2, Price: 100},
        },
    }
    
    err = saga.Execute(ctx, order)
    assert.NoError(t, err)
}
```

## Configuración Docker Compose

```yaml
version: '3.8'

services:
  rabbitmq:
    image: rabbitmq:3-management
    ports:
      - "5672:5672"
      - "15672:15672"
    environment:
      RABBITMQ_DEFAULT_USER: admin
      RABBITMQ_DEFAULT_PASS: admin
    volumes:
      - rabbitmq_data:/var/lib/rabbitmq
    
  kafka:
    image: confluentinc/cp-kafka:latest
    depends_on:
      - zookeeper
    ports:
      - "9092:9092"
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9092
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
    
  zookeeper:
    image: confluentinc/cp-zookeeper:latest
    ports:
      - "2181:2181"
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
      ZOOKEEPER_TICK_TIME: 2000
    
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    command: redis-server --appendonly yes
    volumes:
      - redis_data:/data
    
  nats:
    image: nats:latest
    ports:
      - "4222:4222"
      - "8222:8222"
    command: "-js -m 8222"
    
  postgres:
    image: postgres:15
    ports:
      - "5432:5432"
    environment:
      POSTGRES_DB: orders
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: admin
    volumes:
      - postgres_data:/var/lib/postgresql/data

volumes:
  rabbitmq_data:
  redis_data:
  postgres_data:
```

## Ejemplo de Uso

```go
func main() {
    // Configuración
    cfg := LoadConfig()
    
    // Crear broker factory
    factory := NewBrokerFactory(cfg)
    
    // Crear servicios
    orderBroker, _ := factory.CreateBroker("rabbitmq")
    eventBroker, _ := factory.CreateBroker("kafka")
    cacheBroker, _ := factory.CreateBroker("redis")
    rpcBroker, _ := factory.CreateBroker("nats")
    
    // Iniciar servicios
    ctx := context.Background()
    
    // Order Service
    orderService := NewOrderService(orderBroker)
    go orderService.Start(ctx)
    
    // Inventory Service
    inventoryService := NewInventoryService(rpcBroker)
    go inventoryService.Start(ctx)
    
    // Analytics Service
    analyticsService := NewAnalyticsService(eventBroker)
    go analyticsService.Start(ctx)
    
    // API Gateway
    gateway := NewAPIGateway(orderBroker)
    gateway.Run(":8080")
}
```

## Puntos Extra

1. **Implementar Event Sourcing** con Kafka
2. **Distributed Tracing** con Jaeger
3. **Grafana Dashboard** para visualización
4. **Chaos Engineering** tests
5. **Message Encryption** end-to-end
6. **Multi-tenancy** support
7. **Rate Limiting** por cliente
8. **API Gateway** con GraphQL subscriptions