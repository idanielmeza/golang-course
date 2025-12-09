# Ejercicio: Sistema de E-commerce con Microservicios

## Objetivo
Construir un sistema completo de e-commerce usando arquitectura de microservicios con gRPC, implementando patrones avanzados como saga, event sourcing y CQRS.

## Arquitectura del Sistema

El sistema constará de los siguientes microservicios:

1. **User Service**: Gestión de usuarios y autenticación
2. **Product Service**: Catálogo de productos
3. **Inventory Service**: Control de inventario
4. **Cart Service**: Carrito de compras
5. **Order Service**: Procesamiento de pedidos
6. **Payment Service**: Procesamiento de pagos
7. **Notification Service**: Envío de notificaciones
8. **API Gateway**: Punto de entrada REST/GraphQL

## Requisitos Funcionales

### 1. User Service
- Registro y autenticación de usuarios
- Gestión de perfiles
- Roles y permisos (cliente, vendedor, admin)
- OAuth2 integration

### 2. Product Service
- CRUD de productos
- Categorías y tags
- Búsqueda y filtrado
- Reviews y ratings

### 3. Inventory Service
- Control de stock en tiempo real
- Reservas temporales
- Múltiples almacenes
- Alertas de stock bajo

### 4. Cart Service
- Gestión de carrito persistente
- Cálculo de precios y descuentos
- Validación de disponibilidad
- Carrito abandonado recovery

### 5. Order Service
- Creación de pedidos (Saga pattern)
- Estados de pedido
- Historial de pedidos
- Cancelaciones y devoluciones

### 6. Payment Service
- Múltiples métodos de pago
- Integración con pasarelas
- Reembolsos
- Detección de fraude

### 7. Notification Service
- Email y SMS
- Push notifications
- Webhooks
- Templates personalizables

## Requisitos Técnicos

### 1. Comunicación
- gRPC para comunicación interna
- REST/GraphQL gateway para clientes
- Event streaming con Kafka
- Service mesh con Istio

### 2. Datos
- Cada servicio con su propia base de datos
- Event sourcing para auditoría
- CQRS para lecturas optimizadas
- Cache distribuido con Redis

### 3. Seguridad
- mTLS entre servicios
- JWT para autenticación
- Rate limiting
- API keys para terceros

### 4. Observabilidad
- Distributed tracing con Jaeger
- Métricas con Prometheus
- Logs centralizados con ELK
- Health checks

## Estructura del Proyecto

```
ejercicio/
├── protos/
│   ├── user/
│   │   └── v1/
│   │       └── user.proto
│   ├── product/
│   │   └── v1/
│   │       └── product.proto
│   ├── inventory/
│   │   └── v1/
│   │       └── inventory.proto
│   ├── cart/
│   │   └── v1/
│   │       └── cart.proto
│   ├── order/
│   │   └── v1/
│   │       └── order.proto
│   ├── payment/
│   │   └── v1/
│   │       └── payment.proto
│   └── common/
│       └── v1/
│           ├── money.proto
│           ├── pagination.proto
│           └── errors.proto
├── services/
│   ├── user/
│   ├── product/
│   ├── inventory/
│   ├── cart/
│   ├── order/
│   ├── payment/
│   └── notification/
├── api-gateway/
├── pkg/
│   ├── auth/
│   ├── database/
│   ├── messaging/
│   ├── tracing/
│   └── utils/
├── deployments/
│   ├── docker/
│   ├── kubernetes/
│   └── terraform/
├── scripts/
├── Makefile
└── docker-compose.yml
```

## Definiciones Proto

### Common Types

```protobuf
syntax = "proto3";

package common.v1;

option go_package = "github.com/company/ecommerce/gen/common/v1;commonv1";

// Money representation
message Money {
  string currency_code = 1; // ISO 4217
  // Amount in minor units (e.g., cents)
  int64 units = 2;
  int32 nanos = 3;
}

// Pagination
message PageRequest {
  int32 page_size = 1;
  string page_token = 2;
}

message PageResponse {
  string next_page_token = 1;
  int32 total_items = 2;
}

// Error details
message ErrorDetails {
  string code = 1;
  string message = 2;
  map<string, string> metadata = 3;
}

// Address
message Address {
  string street = 1;
  string city = 2;
  string state = 3;
  string country = 4;
  string postal_code = 5;
}
```

### Order Service Proto

```protobuf
syntax = "proto3";

package order.v1;

import "google/protobuf/timestamp.proto";
import "common/v1/money.proto";
import "common/v1/pagination.proto";

option go_package = "github.com/company/ecommerce/gen/order/v1;orderv1";

service OrderService {
  // Commands (Write)
  rpc CreateOrder(CreateOrderRequest) returns (CreateOrderResponse);
  rpc CancelOrder(CancelOrderRequest) returns (CancelOrderResponse);
  rpc UpdateOrderStatus(UpdateOrderStatusRequest) returns (UpdateOrderStatusResponse);
  
  // Queries (Read)
  rpc GetOrder(GetOrderRequest) returns (GetOrderResponse);
  rpc ListOrders(ListOrdersRequest) returns (ListOrdersResponse);
  rpc GetOrderHistory(GetOrderHistoryRequest) returns (stream OrderEvent);
  
  // Streaming
  rpc WatchOrderStatus(WatchOrderStatusRequest) returns (stream OrderStatusUpdate);
}

message Order {
  string id = 1;
  string user_id = 2;
  repeated OrderItem items = 3;
  common.v1.Money subtotal = 4;
  common.v1.Money tax = 5;
  common.v1.Money shipping = 6;
  common.v1.Money total = 7;
  OrderStatus status = 8;
  ShippingAddress shipping_address = 9;
  PaymentInfo payment_info = 10;
  google.protobuf.Timestamp created_at = 11;
  google.protobuf.Timestamp updated_at = 12;
}

message OrderItem {
  string product_id = 1;
  string variant_id = 2;
  int32 quantity = 3;
  common.v1.Money price = 4;
  common.v1.Money total = 5;
}

enum OrderStatus {
  ORDER_STATUS_UNSPECIFIED = 0;
  ORDER_STATUS_PENDING = 1;
  ORDER_STATUS_CONFIRMED = 2;
  ORDER_STATUS_PROCESSING = 3;
  ORDER_STATUS_SHIPPED = 4;
  ORDER_STATUS_DELIVERED = 5;
  ORDER_STATUS_CANCELLED = 6;
  ORDER_STATUS_REFUNDED = 7;
}

message ShippingAddress {
  string name = 1;
  common.v1.Address address = 2;
  string phone = 3;
  string email = 4;
}

message PaymentInfo {
  string payment_method = 1;
  string transaction_id = 2;
  PaymentStatus status = 3;
}

enum PaymentStatus {
  PAYMENT_STATUS_UNSPECIFIED = 0;
  PAYMENT_STATUS_PENDING = 1;
  PAYMENT_STATUS_PROCESSING = 2;
  PAYMENT_STATUS_COMPLETED = 3;
  PAYMENT_STATUS_FAILED = 4;
  PAYMENT_STATUS_REFUNDED = 5;
}

// Event Sourcing
message OrderEvent {
  string event_id = 1;
  string order_id = 2;
  string event_type = 3;
  google.protobuf.Any payload = 4;
  string user_id = 5;
  google.protobuf.Timestamp timestamp = 6;
}
```

## Implementación de Servicios

### Order Service con Saga

```go
type OrderService struct {
    orderv1.UnimplementedOrderServiceServer
    repo            OrderRepository
    eventStore      EventStore
    productClient   productv1.ProductServiceClient
    inventoryClient inventoryv1.InventoryServiceClient
    paymentClient   paymentv1.PaymentServiceClient
    sagaManager     *SagaManager
}

func (s *OrderService) CreateOrder(ctx context.Context, 
    req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
    
    // Start distributed transaction
    saga := s.sagaManager.NewSaga("create_order")
    
    // Step 1: Validate products
    saga.AddStep(&SagaStep{
        Name: "validate_products",
        Action: func() error {
            return s.validateProducts(ctx, req.Items)
        },
        Compensation: func() error {
            // No compensation needed
            return nil
        },
    })
    
    // Step 2: Reserve inventory
    var reservationID string
    saga.AddStep(&SagaStep{
        Name: "reserve_inventory",
        Action: func() error {
            var err error
            reservationID, err = s.reserveInventory(ctx, req.Items)
            return err
        },
        Compensation: func() error {
            return s.releaseInventory(ctx, reservationID)
        },
    })
    
    // Step 3: Process payment
    var paymentID string
    saga.AddStep(&SagaStep{
        Name: "process_payment",
        Action: func() error {
            var err error
            paymentID, err = s.processPayment(ctx, req.PaymentInfo, req.Total)
            return err
        },
        Compensation: func() error {
            return s.refundPayment(ctx, paymentID)
        },
    })
    
    // Step 4: Create order
    var order *Order
    saga.AddStep(&SagaStep{
        Name: "create_order",
        Action: func() error {
            var err error
            order, err = s.createOrderRecord(ctx, req)
            return err
        },
        Compensation: func() error {
            return s.cancelOrderRecord(ctx, order.ID)
        },
    })
    
    // Execute saga
    if err := saga.Execute(ctx); err != nil {
        return nil, status.Errorf(codes.Internal, 
            "failed to create order: %v", err)
    }
    
    // Publish event
    s.publishOrderCreated(ctx, order)
    
    return &orderv1.CreateOrderResponse{
        Order: s.mapOrderToProto(order),
    }, nil
}

// Event Sourcing
func (s *OrderService) GetOrderHistory(req *orderv1.GetOrderHistoryRequest,
    stream orderv1.OrderService_GetOrderHistoryServer) error {
    
    events, err := s.eventStore.GetEvents(stream.Context(), 
        req.OrderId, req.FromTimestamp)
    if err != nil {
        return status.Errorf(codes.Internal, 
            "failed to get events: %v", err)
    }
    
    for _, event := range events {
        if err := stream.Send(s.mapEventToProto(event)); err != nil {
            return err
        }
    }
    
    return nil
}
```

### Service Mesh Integration

```go
// Istio sidecar configuration
apiVersion: v1
kind: Service
metadata:
  name: order-service
  labels:
    app: order
spec:
  ports:
  - port: 50051
    name: grpc
  selector:
    app: order
---
apiVersion: networking.istio.io/v1beta1
kind: VirtualService
metadata:
  name: order-service
spec:
  hosts:
  - order-service
  http:
  - match:
    - headers:
        x-version:
          exact: v2
    route:
    - destination:
        host: order-service
        subset: v2
      weight: 100
  - route:
    - destination:
        host: order-service
        subset: v1
      weight: 90
    - destination:
        host: order-service
        subset: v2
      weight: 10
```

### CQRS Implementation

```go
// Command side
type OrderCommandService struct {
    eventStore EventStore
    publisher  EventPublisher
}

func (s *OrderCommandService) CreateOrder(ctx context.Context, 
    cmd CreateOrderCommand) error {
    
    // Validate command
    if err := cmd.Validate(); err != nil {
        return err
    }
    
    // Create events
    events := []Event{
        OrderCreatedEvent{
            OrderID:   cmd.OrderID,
            UserID:    cmd.UserID,
            Items:     cmd.Items,
            Timestamp: time.Now(),
        },
    }
    
    // Store events
    if err := s.eventStore.AppendEvents(ctx, cmd.OrderID, events); err != nil {
        return err
    }
    
    // Publish to event stream
    for _, event := range events {
        s.publisher.Publish(ctx, event)
    }
    
    return nil
}

// Query side
type OrderQueryService struct {
    readDB ReadDatabase
}

func (s *OrderQueryService) GetOrdersByUser(ctx context.Context,
    userID string, pagination Pagination) ([]*OrderView, error) {
    
    return s.readDB.QueryOrders(ctx, 
        "user_id = ?", userID, pagination)
}

// Event handler for projections
type OrderProjector struct {
    readDB ReadDatabase
}

func (p *OrderProjector) Handle(ctx context.Context, event Event) error {
    switch e := event.(type) {
    case OrderCreatedEvent:
        return p.handleOrderCreated(ctx, e)
    case OrderCancelledEvent:
        return p.handleOrderCancelled(ctx, e)
    default:
        return nil
    }
}
```

### API Gateway

```go
type APIGateway struct {
    userClient      userv1.UserServiceClient
    productClient   productv1.ProductServiceClient
    cartClient      cartv1.CartServiceClient
    orderClient     orderv1.OrderServiceClient
}

// REST endpoint
func (g *APIGateway) CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
    var req CreateOrderRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    // Get user from token
    userID := r.Context().Value("userID").(string)
    
    // Get cart items
    cart, err := g.cartClient.GetCart(r.Context(), 
        &cartv1.GetCartRequest{UserId: userID})
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    // Create order
    order, err := g.orderClient.CreateOrder(r.Context(),
        &orderv1.CreateOrderRequest{
            UserId:          userID,
            Items:           g.mapCartItemsToOrderItems(cart.Items),
            ShippingAddress: req.ShippingAddress,
            PaymentInfo:     req.PaymentInfo,
        })
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    // Clear cart
    g.cartClient.ClearCart(r.Context(), 
        &cartv1.ClearCartRequest{UserId: userID})
    
    json.NewEncoder(w).Encode(order)
}

// GraphQL resolver
type Resolver struct {
    gateway *APIGateway
}

func (r *Resolver) CreateOrder(ctx context.Context, 
    input CreateOrderInput) (*Order, error) {
    
    // Similar implementation using GraphQL types
    return nil, nil
}
```

## Testing

### Integration Tests

```go
func TestOrderSaga(t *testing.T) {
    // Start test containers
    ctx := context.Background()
    
    network, _ := testcontainers.GenericNetwork(ctx, 
        testcontainers.GenericNetworkRequest{
            NetworkRequest: testcontainers.NetworkRequest{
                Name: "test-network",
            },
        })
    defer network.Remove(ctx)
    
    // Start services
    postgres := startPostgres(ctx, t, network)
    kafka := startKafka(ctx, t, network)
    
    // Initialize services
    orderService := setupOrderService(postgres, kafka)
    inventoryService := setupInventoryService(postgres)
    paymentService := setupPaymentService(postgres)
    
    // Create test order
    req := &orderv1.CreateOrderRequest{
        UserId: "test-user",
        Items: []*orderv1.OrderItem{
            {
                ProductId: "prod-1",
                Quantity:  2,
                Price:     &commonv1.Money{Units: 1000},
            },
        },
    }
    
    resp, err := orderService.CreateOrder(ctx, req)
    require.NoError(t, err)
    assert.NotEmpty(t, resp.Order.Id)
    
    // Verify inventory was reserved
    inventory, _ := inventoryService.GetInventory(ctx, 
        &inventoryv1.GetInventoryRequest{ProductId: "prod-1"})
    assert.Equal(t, int32(8), inventory.Available) // Started with 10
    
    // Verify payment was processed
    payment, _ := paymentService.GetPayment(ctx,
        &paymentv1.GetPaymentRequest{
            PaymentId: resp.Order.PaymentInfo.TransactionId,
        })
    assert.Equal(t, paymentv1.PaymentStatus_PAYMENT_STATUS_COMPLETED, 
        payment.Status)
}
```

### Load Testing

```go
func BenchmarkOrderCreation(b *testing.B) {
    client := setupTestClient()
    
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            _, err := client.CreateOrder(context.Background(),
                generateRandomOrder())
            if err != nil {
                b.Error(err)
            }
        }
    })
}
```

## Deployment

### Kubernetes Manifests

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: order-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: order-service
  template:
    metadata:
      labels:
        app: order-service
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "2112"
    spec:
      containers:
      - name: order-service
        image: company/order-service:v1.0.0
        ports:
        - containerPort: 50051
          name: grpc
        - containerPort: 2112
          name: metrics
        env:
        - name: DB_HOST
          valueFrom:
            secretKeyRef:
              name: order-db-secret
              key: host
        livenessProbe:
          grpc:
            port: 50051
        readinessProbe:
          grpc:
            port: 50051
        resources:
          requests:
            cpu: 100m
            memory: 128Mi
          limits:
            cpu: 500m
            memory: 512Mi
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: order-service-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: order-service
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Pods
    pods:
      metric:
        name: grpc_requests_per_second
      target:
        type: AverageValue
        averageValue: "1000"
```

## Monitoring Dashboard

```go
// Grafana dashboard configuration
{
  "dashboard": {
    "title": "E-commerce Microservices",
    "panels": [
      {
        "title": "Order Creation Rate",
        "targets": [
          {
            "expr": "rate(orders_created_total[5m])"
          }
        ]
      },
      {
        "title": "Service Latency",
        "targets": [
          {
            "expr": "histogram_quantile(0.99, grpc_server_handling_seconds_bucket)"
          }
        ]
      },
      {
        "title": "Saga Success Rate",
        "targets": [
          {
            "expr": "rate(saga_completed_total[5m]) / rate(saga_started_total[5m])"
          }
        ]
      }
    ]
  }
}
```

## Puntos Extra

1. **Event Sourcing Completo**: Implementar proyecciones y snapshots
2. **Distributed Caching**: Implementar cache con consistencia eventual
3. **Feature Flags**: Sistema de feature toggles
4. **A/B Testing**: Framework para experimentos
5. **Recommendation Engine**: Servicio de recomendaciones con ML
6. **Real-time Analytics**: Stream processing con Apache Flink
7. **Multi-tenancy**: Soporte para múltiples tiendas
8. **Global Distribution**: Replicación multi-región