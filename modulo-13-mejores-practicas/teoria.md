# Módulo 13: Mejores Prácticas y Patrones

## Introducción

Este módulo final consolida las mejores prácticas, patrones de diseño y principios arquitectónicos para construir aplicaciones Go robustas y mantenibles.

## Principios SOLID en Go

### 1. Single Responsibility Principle (SRP)

```go
// MALO: Múltiples responsabilidades
type User struct {
    ID    string
    Email string
}

func (u *User) Save() error {
    // Lógica de persistencia mezclada con dominio
    db, _ := sql.Open("postgres", "...")
    _, err := db.Exec("INSERT INTO users...")
    return err
}

func (u *User) SendWelcomeEmail() error {
    // Lógica de email mezclada con dominio
    smtp.SendMail(...)
    return nil
}

// BUENO: Responsabilidades separadas
type User struct {
    ID    string
    Email string
}

type UserRepository interface {
    Save(user *User) error
    FindByID(id string) (*User, error)
}

type EmailService interface {
    SendWelcome(user *User) error
}

type UserService struct {
    repo  UserRepository
    email EmailService
}

func (s *UserService) CreateUser(email string) error {
    user := &User{
        ID:    generateID(),
        Email: email,
    }
    
    if err := s.repo.Save(user); err != nil {
        return err
    }
    
    return s.email.SendWelcome(user)
}
```

### 2. Open/Closed Principle

```go
// Abierto para extensión, cerrado para modificación
type PaymentProcessor interface {
    ProcessPayment(amount float64) error
}

type PaymentService struct {
    processors map[string]PaymentProcessor
}

func (s *PaymentService) Process(method string, amount float64) error {
    processor, ok := s.processors[method]
    if !ok {
        return fmt.Errorf("unsupported payment method: %s", method)
    }
    
    return processor.ProcessPayment(amount)
}

// Fácil agregar nuevos métodos de pago sin modificar código existente
type StripeProcessor struct {
    apiKey string
}

func (p *StripeProcessor) ProcessPayment(amount float64) error {
    // Implementación Stripe
    return nil
}

type PayPalProcessor struct {
    clientID string
}

func (p *PayPalProcessor) ProcessPayment(amount float64) error {
    // Implementación PayPal
    return nil
}
```

### 3. Liskov Substitution Principle

```go
// Las subclases deben ser sustituibles por sus clases base
type Storage interface {
    Save(key string, data []byte) error
    Load(key string) ([]byte, error)
}

// Implementaciones correctas
type FileStorage struct {
    basePath string
}

func (s *FileStorage) Save(key string, data []byte) error {
    return os.WriteFile(filepath.Join(s.basePath, key), data, 0644)
}

func (s *FileStorage) Load(key string) ([]byte, error) {
    return os.ReadFile(filepath.Join(s.basePath, key))
}

type S3Storage struct {
    bucket string
    client *s3.Client
}

func (s *S3Storage) Save(key string, data []byte) error {
    _, err := s.client.PutObject(context.Background(), &s3.PutObjectInput{
        Bucket: &s.bucket,
        Key:    &key,
        Body:   bytes.NewReader(data),
    })
    return err
}

func (s *S3Storage) Load(key string) ([]byte, error) {
    result, err := s.client.GetObject(context.Background(), &s3.GetObjectInput{
        Bucket: &s.bucket,
        Key:    &key,
    })
    if err != nil {
        return nil, err
    }
    return io.ReadAll(result.Body)
}

// Ambas implementaciones son intercambiables
func ProcessData(storage Storage, key string, data []byte) error {
    if err := storage.Save(key, data); err != nil {
        return err
    }
    
    loaded, err := storage.Load(key)
    if err != nil {
        return err
    }
    
    // Procesar datos...
    return nil
}
```

### 4. Interface Segregation Principle

```go
// MALO: Interface demasiado grande
type Worker interface {
    Work()
    Sleep()
    Eat()
    GetPaid()
}

// BUENO: Interfaces pequeñas y específicas
type Workable interface {
    Work()
}

type Sleepable interface {
    Sleep()
}

type Eatable interface {
    Eat()
}

type Payable interface {
    GetPaid()
}

// Los tipos implementan solo lo que necesitan
type Robot struct{}

func (r *Robot) Work() {
    // Los robots trabajan
}

type Human struct{}

func (h *Human) Work() {}
func (h *Human) Sleep() {}
func (h *Human) Eat() {}
func (h *Human) GetPaid() {}
```

### 5. Dependency Inversion Principle

```go
// Depender de abstracciones, no de concreciones

// MALO: Dependencia directa
type OrderService struct {
    db *sql.DB // Dependencia concreta
}

// BUENO: Dependencia de abstracción
type OrderRepository interface {
    Save(order *Order) error
    FindByID(id string) (*Order, error)
}

type OrderService struct {
    repo OrderRepository // Dependencia de interfaz
}

// Permite inyectar diferentes implementaciones
func NewOrderService(repo OrderRepository) *OrderService {
    return &OrderService{repo: repo}
}
```

## Clean Architecture

### Estructura de Capas

```
project/
├── cmd/                    # Entry points
│   ├── api/
│   └── worker/
├── internal/
│   ├── domain/            # Entidades y lógica de negocio
│   │   ├── user.go
│   │   └── order.go
│   ├── usecase/           # Casos de uso / Aplicación
│   │   ├── user/
│   │   └── order/
│   ├── adapter/           # Adaptadores de interface
│   │   ├── http/          # HTTP handlers
│   │   ├── grpc/          # gRPC handlers
│   │   └── repository/    # Implementaciones de repositorio
│   └── infrastructure/    # Frameworks y drivers
│       ├── database/
│       ├── cache/
│       └── messaging/
└── pkg/                   # Bibliotecas compartidas
```

### Implementación de Clean Architecture

```go
// Domain Layer - Entidad
package domain

type Order struct {
    ID         string
    CustomerID string
    Items      []OrderItem
    Status     OrderStatus
    Total      Money
    CreatedAt  time.Time
}

// Reglas de negocio en la entidad
func (o *Order) CanBeCancelled() bool {
    return o.Status == OrderStatusPending || 
           o.Status == OrderStatusProcessing
}

func (o *Order) Cancel() error {
    if !o.CanBeCancelled() {
        return ErrOrderCannotBeCancelled
    }
    o.Status = OrderStatusCancelled
    return nil
}

// Use Case Layer
package usecase

type OrderUseCase struct {
    orderRepo      OrderRepository
    paymentService PaymentService
    eventPublisher EventPublisher
}

type CreateOrderInput struct {
    CustomerID string
    Items      []OrderItemInput
}

func (uc *OrderUseCase) CreateOrder(ctx context.Context, 
    input CreateOrderInput) (*domain.Order, error) {
    
    // Validación de entrada
    if err := uc.validateInput(input); err != nil {
        return nil, err
    }
    
    // Crear orden
    order := domain.NewOrder(input.CustomerID, input.Items)
    
    // Procesar pago
    if err := uc.paymentService.Process(ctx, order); err != nil {
        return nil, fmt.Errorf("payment failed: %w", err)
    }
    
    // Guardar orden
    if err := uc.orderRepo.Save(ctx, order); err != nil {
        // Compensar pago
        uc.paymentService.Refund(ctx, order)
        return nil, fmt.Errorf("failed to save order: %w", err)
    }
    
    // Publicar evento
    uc.eventPublisher.Publish(ctx, OrderCreatedEvent{
        OrderID:    order.ID,
        CustomerID: order.CustomerID,
        Total:      order.Total,
    })
    
    return order, nil
}

// Adapter Layer - HTTP
package http

type OrderHandler struct {
    useCase *usecase.OrderUseCase
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    var req CreateOrderRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "invalid request")
        return
    }
    
    input := usecase.CreateOrderInput{
        CustomerID: req.CustomerID,
        Items:      mapItems(req.Items),
    }
    
    order, err := h.useCase.CreateOrder(r.Context(), input)
    if err != nil {
        respondError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    respondJSON(w, http.StatusCreated, mapOrderToResponse(order))
}
```

## Domain-Driven Design (DDD)

### Aggregates

```go
// Aggregate Root
type User struct {
    ID       string
    Email    string
    Profile  UserProfile    // Value Object
    Settings UserSettings   // Value Object
    Events   []DomainEvent  // Domain Events
}

// Value Objects
type UserProfile struct {
    FirstName string
    LastName  string
    Avatar    string
}

type Email string

func NewEmail(value string) (Email, error) {
    if !isValidEmail(value) {
        return "", ErrInvalidEmail
    }
    return Email(value), nil
}

// Repository solo para Aggregate Roots
type UserRepository interface {
    Save(user *User) error
    FindByID(id string) (*User, error)
    FindByEmail(email Email) (*User, error)
}

// Domain Service cuando la lógica no pertenece a una entidad
type UserRegistrationService struct {
    userRepo     UserRepository
    emailService EmailService
}

func (s *UserRegistrationService) Register(email, password string) (*User, error) {
    // Verificar email único
    existing, _ := s.userRepo.FindByEmail(Email(email))
    if existing != nil {
        return nil, ErrEmailAlreadyExists
    }
    
    // Crear usuario
    user := NewUser(email, password)
    
    // Guardar
    if err := s.userRepo.Save(user); err != nil {
        return nil, err
    }
    
    // Side effects
    s.emailService.SendWelcome(user)
    
    return user, nil
}
```

### Domain Events

```go
type DomainEvent interface {
    EventName() string
    OccurredAt() time.Time
}

type EventPublisher interface {
    Publish(ctx context.Context, events ...DomainEvent) error
}

// Aggregate con eventos
type Order struct {
    // ... fields
    events []DomainEvent
}

func (o *Order) AddEvent(event DomainEvent) {
    o.events = append(o.events, event)
}

func (o *Order) Events() []DomainEvent {
    return o.events
}

func (o *Order) ClearEvents() {
    o.events = nil
}

// Evento específico
type OrderCreatedEvent struct {
    OrderID    string
    CustomerID string
    Total      Money
    Timestamp  time.Time
}

func (e OrderCreatedEvent) EventName() string {
    return "order.created"
}

func (e OrderCreatedEvent) OccurredAt() time.Time {
    return e.Timestamp
}

// Repository con manejo de eventos
func (r *OrderRepository) Save(ctx context.Context, order *Order) error {
    // Transacción
    err := r.db.Transaction(func(tx *sql.Tx) error {
        // Guardar orden
        if err := r.saveOrder(tx, order); err != nil {
            return err
        }
        
        // Publicar eventos
        for _, event := range order.Events() {
            if err := r.eventStore.Store(tx, event); err != nil {
                return err
            }
        }
        
        return nil
    })
    
    if err == nil {
        // Publicar eventos después de commit
        r.eventPublisher.Publish(ctx, order.Events()...)
        order.ClearEvents()
    }
    
    return err
}
```

## Patrones de Diseño

### 1. Factory Pattern

```go
// Factory para crear diferentes tipos de notificaciones
type NotificationType string

const (
    EmailNotification NotificationType = "email"
    SMSNotification   NotificationType = "sms"
    PushNotification  NotificationType = "push"
)

type Notification interface {
    Send(to string, message string) error
}

type NotificationFactory struct {
    emailClient *EmailClient
    smsClient   *SMSClient
    pushClient  *PushClient
}

func (f *NotificationFactory) Create(notifType NotificationType) (Notification, error) {
    switch notifType {
    case EmailNotification:
        return &EmailNotifier{client: f.emailClient}, nil
    case SMSNotification:
        return &SMSNotifier{client: f.smsClient}, nil
    case PushNotification:
        return &PushNotifier{client: f.pushClient}, nil
    default:
        return nil, fmt.Errorf("unknown notification type: %s", notifType)
    }
}
```

### 2. Builder Pattern

```go
// Builder para configuraciones complejas
type ServerConfig struct {
    Host         string
    Port         int
    TLS          bool
    CertFile     string
    KeyFile      string
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
    IdleTimeout  time.Duration
}

type ServerBuilder struct {
    config ServerConfig
}

func NewServerBuilder() *ServerBuilder {
    return &ServerBuilder{
        config: ServerConfig{
            Host:         "localhost",
            Port:         8080,
            ReadTimeout:  30 * time.Second,
            WriteTimeout: 30 * time.Second,
            IdleTimeout:  60 * time.Second,
        },
    }
}

func (b *ServerBuilder) WithHost(host string) *ServerBuilder {
    b.config.Host = host
    return b
}

func (b *ServerBuilder) WithPort(port int) *ServerBuilder {
    b.config.Port = port
    return b
}

func (b *ServerBuilder) WithTLS(certFile, keyFile string) *ServerBuilder {
    b.config.TLS = true
    b.config.CertFile = certFile
    b.config.KeyFile = keyFile
    return b
}

func (b *ServerBuilder) WithTimeouts(read, write, idle time.Duration) *ServerBuilder {
    b.config.ReadTimeout = read
    b.config.WriteTimeout = write
    b.config.IdleTimeout = idle
    return b
}

func (b *ServerBuilder) Build() (*Server, error) {
    if b.config.TLS && (b.config.CertFile == "" || b.config.KeyFile == "") {
        return nil, errors.New("TLS enabled but cert/key files not provided")
    }
    
    return &Server{config: b.config}, nil
}

// Uso
server, err := NewServerBuilder().
    WithHost("0.0.0.0").
    WithPort(443).
    WithTLS("cert.pem", "key.pem").
    WithTimeouts(1*time.Minute, 1*time.Minute, 2*time.Minute).
    Build()
```

### 3. Strategy Pattern

```go
// Estrategias de compresión
type CompressionStrategy interface {
    Compress(data []byte) ([]byte, error)
    Decompress(data []byte) ([]byte, error)
}

type GzipStrategy struct{}

func (g *GzipStrategy) Compress(data []byte) ([]byte, error) {
    var buf bytes.Buffer
    w := gzip.NewWriter(&buf)
    _, err := w.Write(data)
    w.Close()
    return buf.Bytes(), err
}

type ZstdStrategy struct {
    level int
}

func (z *ZstdStrategy) Compress(data []byte) ([]byte, error) {
    return zstd.Compress(nil, data, z.level)
}

// Context que usa la estrategia
type FileCompressor struct {
    strategy CompressionStrategy
}

func (f *FileCompressor) CompressFile(path string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return err
    }
    
    compressed, err := f.strategy.Compress(data)
    if err != nil {
        return err
    }
    
    return os.WriteFile(path+".compressed", compressed, 0644)
}
```

### 4. Observer Pattern

```go
// Observable
type EventBus struct {
    mu        sync.RWMutex
    observers map[string][]Observer
}

type Observer interface {
    OnEvent(event Event)
}

type Event struct {
    Type string
    Data interface{}
}

func (eb *EventBus) Subscribe(eventType string, observer Observer) {
    eb.mu.Lock()
    defer eb.mu.Unlock()
    
    eb.observers[eventType] = append(eb.observers[eventType], observer)
}

func (eb *EventBus) Publish(event Event) {
    eb.mu.RLock()
    observers := eb.observers[event.Type]
    eb.mu.RUnlock()
    
    for _, observer := range observers {
        go observer.OnEvent(event) // Async notification
    }
}

// Observer implementation
type MetricsCollector struct {
    counter *prometheus.CounterVec
}

func (m *MetricsCollector) OnEvent(event Event) {
    m.counter.WithLabelValues(event.Type).Inc()
}
```

## Project Layout Best Practices

### Standard Go Project Layout

```
myproject/
├── cmd/                      # Main applications
│   ├── myapp/
│   │   └── main.go
│   └── myapp-cli/
│       └── main.go
├── internal/                 # Private application code
│   ├── config/
│   ├── models/
│   ├── services/
│   └── handlers/
├── pkg/                      # Public libraries
│   ├── httputil/
│   └── stringutil/
├── api/                      # API definitions
│   ├── openapi/
│   └── proto/
├── web/                      # Web assets
│   ├── static/
│   └── templates/
├── scripts/                  # Build/install scripts
├── deployments/              # Deployment configurations
│   ├── docker/
│   └── k8s/
├── test/                     # Additional test apps and data
├── docs/                     # Design and user documents
├── tools/                    # Supporting tools
├── examples/                 # Examples
├── third_party/             # External helpers
├── githooks/                # Git hooks
├── assets/                  # Other assets
├── .gitignore
├── .golangci.yml           # Linter config
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## Testing Best Practices

### Table-Driven Tests

```go
func TestCalculatePrice(t *testing.T) {
    tests := []struct {
        name     string
        price    float64
        quantity int
        discount float64
        want     float64
        wantErr  bool
    }{
        {
            name:     "normal calculation",
            price:    100.0,
            quantity: 2,
            discount: 0.1,
            want:     180.0,
            wantErr:  false,
        },
        {
            name:     "zero quantity",
            price:    100.0,
            quantity: 0,
            discount: 0.1,
            want:     0.0,
            wantErr:  false,
        },
        {
            name:     "negative price",
            price:    -100.0,
            quantity: 2,
            discount: 0.1,
            want:     0.0,
            wantErr:  true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := CalculatePrice(tt.price, tt.quantity, tt.discount)
            
            if (err != nil) != tt.wantErr {
                t.Errorf("CalculatePrice() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            
            if !floatEquals(got, tt.want) {
                t.Errorf("CalculatePrice() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Test Fixtures

```go
// testdata/fixtures.go
package testdata

import (
    "time"
    "myapp/domain"
)

func NewTestUser(opts ...func(*domain.User)) *domain.User {
    user := &domain.User{
        ID:        "test-user-123",
        Email:     "test@example.com",
        Name:      "Test User",
        CreatedAt: time.Now(),
    }
    
    for _, opt := range opts {
        opt(user)
    }
    
    return user
}

// Test options
func WithEmail(email string) func(*domain.User) {
    return func(u *domain.User) {
        u.Email = email
    }
}

func WithName(name string) func(*domain.User) {
    return func(u *domain.User) {
        u.Name = name
    }
}

// Usage in tests
func TestUserService(t *testing.T) {
    user := testdata.NewTestUser(
        testdata.WithEmail("custom@example.com"),
        testdata.WithName("Custom Name"),
    )
    
    // Use user in test...
}
```

## Error Handling Best Practices

### Custom Error Types

```go
// Domain errors
type DomainError struct {
    Code    string
    Message string
    Err     error
}

func (e *DomainError) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
    }
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error {
    return e.Err
}

// Sentinel errors
var (
    ErrNotFound         = &DomainError{Code: "NOT_FOUND", Message: "resource not found"}
    ErrInvalidInput     = &DomainError{Code: "INVALID_INPUT", Message: "invalid input provided"}
    ErrUnauthorized     = &DomainError{Code: "UNAUTHORIZED", Message: "unauthorized access"}
    ErrInsufficientFunds = &DomainError{Code: "INSUFFICIENT_FUNDS", Message: "insufficient funds"}
)

// Error wrapping
func ProcessOrder(orderID string) error {
    order, err := findOrder(orderID)
    if err != nil {
        return fmt.Errorf("process order %s: %w", orderID, err)
    }
    
    if err := validateOrder(order); err != nil {
        return fmt.Errorf("invalid order %s: %w", orderID, err)
    }
    
    return nil
}
```

## Configuration Management

```go
// Configuration struct
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    Auth     AuthConfig     `mapstructure:"auth"`
}

type ServerConfig struct {
    Host string        `mapstructure:"host" validate:"required"`
    Port int           `mapstructure:"port" validate:"required,min=1,max=65535"`
    Mode string        `mapstructure:"mode" validate:"required,oneof=debug release"`
}

// Configuration loading with Viper
func LoadConfig(path string) (*Config, error) {
    viper.SetConfigFile(path)
    viper.SetConfigType("yaml")
    
    // Environment variables override
    viper.AutomaticEnv()
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    
    // Defaults
    viper.SetDefault("server.port", 8080)
    viper.SetDefault("server.mode", "debug")
    
    if err := viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }
    
    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }
    
    // Validate
    validate := validator.New()
    if err := validate.Struct(config); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }
    
    return &config, nil
}
```

## Graceful Shutdown

```go
func main() {
    // Initialize services
    server := setupServer()
    
    // Start server
    go func() {
        if err := server.Start(); err != nil && err != http.ErrServerClosed {
            log.Fatal("Server failed to start:", err)
        }
    }()
    
    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    log.Println("Shutting down server...")
    
    // Graceful shutdown with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    // Shutdown sequence
    var wg sync.WaitGroup
    
    // 1. Stop accepting new requests
    wg.Add(1)
    go func() {
        defer wg.Done()
        if err := server.Shutdown(ctx); err != nil {
            log.Printf("Server shutdown error: %v", err)
        }
    }()
    
    // 2. Close database connections
    wg.Add(1)
    go func() {
        defer wg.Done()
        if err := db.Close(); err != nil {
            log.Printf("Database close error: %v", err)
        }
    }()
    
    // 3. Flush logs/metrics
    wg.Add(1)
    go func() {
        defer wg.Done()
        metrics.Flush()
        logger.Sync()
    }()
    
    // Wait for all cleanup
    done := make(chan struct{})
    go func() {
        wg.Wait()
        close(done)
    }()
    
    select {
    case <-done:
        log.Println("Server shutdown complete")
    case <-ctx.Done():
        log.Println("Shutdown timeout exceeded")
    }
}
```

## Documentation Best Practices

```go
// Package user provides user management functionality.
//
// This package implements the core business logic for user
// registration, authentication, and profile management.
package user

// User represents a system user.
//
// Users are the primary actors in the system and can have
// different roles and permissions.
type User struct {
    // ID is the unique identifier for the user.
    ID string
    
    // Email is the user's email address and login identifier.
    // Must be unique across the system.
    Email string
    
    // Profile contains the user's profile information.
    Profile UserProfile
    
    // CreatedAt is the timestamp when the user was created.
    CreatedAt time.Time
}

// CreateUser creates a new user with the given email and profile.
//
// The email must be unique and valid. If a user with the same
// email already exists, ErrEmailAlreadyExists is returned.
//
// Example:
//     user, err := CreateUser("john@example.com", UserProfile{
//         FirstName: "John",
//         LastName:  "Doe",
//     })
//     if err != nil {
//         log.Fatal(err)
//     }
func CreateUser(email string, profile UserProfile) (*User, error) {
    // Implementation...
}
```

## Code Generation

```go
//go:generate mockgen -source=interfaces.go -destination=mocks/mock_interfaces.go
//go:generate protoc --go_out=. --go-grpc_out=. api/proto/*.proto
//go:generate sqlc generate
//go:generate swag init -g cmd/api/main.go

// Makefile targets
.PHONY: generate
generate:
	@echo "Running code generation..."
	@go generate ./...
	@echo "Code generation complete"
```

## Security Best Practices

```go
// Input validation
func ValidateUserInput(input string) error {
    if len(input) > 1000 {
        return errors.New("input too long")
    }
    
    if containsSQLInjection(input) {
        return errors.New("potentially malicious input")
    }
    
    return nil
}

// SQL injection prevention
func GetUser(db *sql.DB, userID string) (*User, error) {
    // Always use parameterized queries
    query := `SELECT id, email, name FROM users WHERE id = $1`
    
    var user User
    err := db.QueryRow(query, userID).Scan(&user.ID, &user.Email, &user.Name)
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}

// Secure password handling
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}

// Rate limiting
type RateLimiter struct {
    limiter *rate.Limiter
    clients map[string]*rate.Limiter
    mu      sync.Mutex
}

func (rl *RateLimiter) Allow(clientID string) bool {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    
    limiter, exists := rl.clients[clientID]
    if !exists {
        limiter = rate.NewLimiter(rate.Limit(10), 100) // 10 req/s, burst 100
        rl.clients[clientID] = limiter
    }
    
    return limiter.Allow()
}
```