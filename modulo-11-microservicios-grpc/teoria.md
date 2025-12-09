# Módulo 11: Microservicios y gRPC

## Introducción a los Microservicios

Los microservicios son una arquitectura donde la aplicación se divide en servicios pequeños, independientes y desplegables por separado. Cada servicio se enfoca en una capacidad de negocio específica.

### Principios de Microservicios

1. **Single Responsibility**: Cada servicio tiene una sola responsabilidad
2. **Autonomía**: Los servicios son independientes
3. **Descentralización**: Datos y decisiones descentralizadas
4. **Failure Isolation**: Los fallos se aíslan a servicios individuales
5. **Continuous Deployment**: Despliegue independiente

## gRPC - Remote Procedure Call

gRPC es un framework RPC moderno, open source y de alto rendimiento desarrollado por Google.

### Características de gRPC

- **Protocol Buffers**: Serialización eficiente
- **HTTP/2**: Multiplexing, streaming, compresión
- **Multi-lenguaje**: Generación de código para múltiples lenguajes
- **Streaming**: Unario, server streaming, client streaming, bidireccional

### Instalación

```bash
# Instalar protoc compiler
# macOS
brew install protobuf

# Linux
apt-get install protobuf-compiler

# Instalar plugins de Go
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## Protocol Buffers

### Definición de Servicios

```protobuf
syntax = "proto3";

package user.v1;

option go_package = "github.com/company/project/gen/user/v1;userv1";

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

// Servicio de usuarios
service UserService {
  // Operaciones unarias
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
  rpc UpdateUser(UpdateUserRequest) returns (UpdateUserResponse);
  rpc DeleteUser(DeleteUserRequest) returns (google.protobuf.Empty);
  
  // Server streaming
  rpc ListUsers(ListUsersRequest) returns (stream User);
  
  // Client streaming
  rpc BatchCreateUsers(stream CreateUserRequest) returns (BatchCreateResponse);
  
  // Bidirectional streaming
  rpc UserChat(stream ChatMessage) returns (stream ChatMessage);
}

// Mensajes
message User {
  string id = 1;
  string email = 2;
  string name = 3;
  UserRole role = 4;
  google.protobuf.Timestamp created_at = 5;
  google.protobuf.Timestamp updated_at = 6;
  map<string, string> metadata = 7;
  repeated string tags = 8;
}

enum UserRole {
  USER_ROLE_UNSPECIFIED = 0;
  USER_ROLE_USER = 1;
  USER_ROLE_ADMIN = 2;
  USER_ROLE_MODERATOR = 3;
}

message CreateUserRequest {
  string email = 1;
  string name = 2;
  string password = 3;
  UserRole role = 4;
}

message CreateUserResponse {
  User user = 1;
}

message GetUserRequest {
  string id = 1;
}

message GetUserResponse {
  User user = 1;
}

message UpdateUserRequest {
  string id = 1;
  // Usar field masks para actualizaciones parciales
  oneof update {
    string name = 2;
    string email = 3;
    UserRole role = 4;
  }
}

message UpdateUserResponse {
  User user = 1;
}

message DeleteUserRequest {
  string id = 1;
}

message ListUsersRequest {
  int32 page_size = 1;
  string page_token = 2;
  string filter = 3;
  string order_by = 4;
}

message BatchCreateResponse {
  repeated User users = 1;
  int32 success_count = 2;
  repeated Error errors = 3;
}

message Error {
  int32 index = 1;
  string message = 2;
}

message ChatMessage {
  string user_id = 1;
  string message = 2;
  google.protobuf.Timestamp timestamp = 3;
}
```

### Generación de Código

```bash
# Generar código Go
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    api/user/v1/user.proto
```

## Implementación del Servidor gRPC

### Servidor Básico

```go
package main

import (
    "context"
    "log"
    "net"
    
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    
    userv1 "github.com/company/project/gen/user/v1"
)

type userServer struct {
    userv1.UnimplementedUserServiceServer
    repository UserRepository
}

// Implementar métodos del servicio
func (s *userServer) CreateUser(ctx context.Context, 
    req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
    
    // Validación
    if req.Email == "" {
        return nil, status.Error(codes.InvalidArgument, "email is required")
    }
    
    // Crear usuario
    user := &User{
        ID:    generateID(),
        Email: req.Email,
        Name:  req.Name,
        Role:  req.Role,
    }
    
    if err := s.repository.Create(ctx, user); err != nil {
        return nil, status.Errorf(codes.Internal, 
            "failed to create user: %v", err)
    }
    
    return &userv1.CreateUserResponse{
        User: mapUserToProto(user),
    }, nil
}

func (s *userServer) GetUser(ctx context.Context,
    req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
    
    user, err := s.repository.GetByID(ctx, req.Id)
    if err != nil {
        if err == ErrNotFound {
            return nil, status.Error(codes.NotFound, "user not found")
        }
        return nil, status.Errorf(codes.Internal, 
            "failed to get user: %v", err)
    }
    
    return &userv1.GetUserResponse{
        User: mapUserToProto(user),
    }, nil
}

// Server streaming
func (s *userServer) ListUsers(req *userv1.ListUsersRequest,
    stream userv1.UserService_ListUsersServer) error {
    
    users, err := s.repository.List(stream.Context(), 
        req.PageSize, req.PageToken)
    if err != nil {
        return status.Errorf(codes.Internal, 
            "failed to list users: %v", err)
    }
    
    for _, user := range users {
        if err := stream.Send(mapUserToProto(user)); err != nil {
            return err
        }
    }
    
    return nil
}

// Client streaming
func (s *userServer) BatchCreateUsers(
    stream userv1.UserService_BatchCreateUsersServer) error {
    
    var users []*userv1.User
    var errors []*userv1.Error
    successCount := int32(0)
    index := int32(0)
    
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            return stream.SendAndClose(&userv1.BatchCreateResponse{
                Users:        users,
                SuccessCount: successCount,
                Errors:       errors,
            })
        }
        if err != nil {
            return err
        }
        
        // Procesar cada request
        user := &User{
            ID:    generateID(),
            Email: req.Email,
            Name:  req.Name,
        }
        
        if err := s.repository.Create(stream.Context(), user); err != nil {
            errors = append(errors, &userv1.Error{
                Index:   index,
                Message: err.Error(),
            })
        } else {
            users = append(users, mapUserToProto(user))
            successCount++
        }
        
        index++
    }
}

// Bidirectional streaming
func (s *userServer) UserChat(
    stream userv1.UserService_UserChatServer) error {
    
    for {
        msg, err := stream.Recv()
        if err == io.EOF {
            return nil
        }
        if err != nil {
            return err
        }
        
        // Broadcast a todos los clientes conectados
        response := &userv1.ChatMessage{
            UserId:    msg.UserId,
            Message:   msg.Message,
            Timestamp: timestamppb.Now(),
        }
        
        if err := stream.Send(response); err != nil {
            return err
        }
    }
}

func main() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }
    
    s := grpc.NewServer()
    userv1.RegisterUserServiceServer(s, &userServer{
        repository: NewUserRepository(),
    })
    
    log.Println("gRPC server listening on :50051")
    if err := s.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}
```

## Cliente gRPC

```go
package main

import (
    "context"
    "io"
    "log"
    "time"
    
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    
    userv1 "github.com/company/project/gen/user/v1"
)

type UserClient struct {
    conn   *grpc.ClientConn
    client userv1.UserServiceClient
}

func NewUserClient(address string) (*UserClient, error) {
    conn, err := grpc.Dial(address, 
        grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        return nil, err
    }
    
    return &UserClient{
        conn:   conn,
        client: userv1.NewUserServiceClient(conn),
    }, nil
}

func (c *UserClient) Close() error {
    return c.conn.Close()
}

// Llamada unaria
func (c *UserClient) CreateUser(ctx context.Context, 
    email, name string) (*userv1.User, error) {
    
    req := &userv1.CreateUserRequest{
        Email: email,
        Name:  name,
        Role:  userv1.UserRole_USER_ROLE_USER,
    }
    
    resp, err := c.client.CreateUser(ctx, req)
    if err != nil {
        return nil, err
    }
    
    return resp.User, nil
}

// Server streaming
func (c *UserClient) ListUsers(ctx context.Context) error {
    req := &userv1.ListUsersRequest{
        PageSize: 100,
    }
    
    stream, err := c.client.ListUsers(ctx, req)
    if err != nil {
        return err
    }
    
    for {
        user, err := stream.Recv()
        if err == io.EOF {
            break
        }
        if err != nil {
            return err
        }
        
        log.Printf("User: %+v", user)
    }
    
    return nil
}

// Client streaming
func (c *UserClient) BatchCreateUsers(ctx context.Context, 
    users []*userv1.CreateUserRequest) (*userv1.BatchCreateResponse, error) {
    
    stream, err := c.client.BatchCreateUsers(ctx)
    if err != nil {
        return nil, err
    }
    
    for _, user := range users {
        if err := stream.Send(user); err != nil {
            return nil, err
        }
    }
    
    return stream.CloseAndRecv()
}

// Bidirectional streaming
func (c *UserClient) StartChat(ctx context.Context, userID string) error {
    stream, err := c.client.UserChat(ctx)
    if err != nil {
        return err
    }
    
    // Goroutine para recibir mensajes
    go func() {
        for {
            msg, err := stream.Recv()
            if err == io.EOF {
                return
            }
            if err != nil {
                log.Printf("Error receiving: %v", err)
                return
            }
            
            log.Printf("[%s] %s: %s", 
                msg.Timestamp.AsTime().Format(time.RFC3339),
                msg.UserId, 
                msg.Message)
        }
    }()
    
    // Enviar mensajes
    scanner := bufio.NewScanner(os.Stdin)
    for scanner.Scan() {
        msg := &userv1.ChatMessage{
            UserId:  userID,
            Message: scanner.Text(),
        }
        
        if err := stream.Send(msg); err != nil {
            return err
        }
    }
    
    return stream.CloseSend()
}
```

## Interceptors (Middleware)

### Server Interceptors

```go
// Unary interceptor
func LoggingUnaryInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    start := time.Now()
    
    // Pre-processing
    log.Printf("Starting RPC: %s", info.FullMethod)
    
    // Call handler
    resp, err := handler(ctx, req)
    
    // Post-processing
    duration := time.Since(start)
    statusCode := codes.OK
    if err != nil {
        statusCode = status.Code(err)
    }
    
    log.Printf("Completed RPC: %s, Status: %s, Duration: %v",
        info.FullMethod, statusCode, duration)
    
    return resp, err
}

// Stream interceptor
func LoggingStreamInterceptor(
    srv interface{},
    ss grpc.ServerStream,
    info *grpc.StreamServerInfo,
    handler grpc.StreamHandler,
) error {
    start := time.Now()
    
    log.Printf("Starting stream RPC: %s", info.FullMethod)
    
    err := handler(srv, ss)
    
    duration := time.Since(start)
    log.Printf("Completed stream RPC: %s, Duration: %v", 
        info.FullMethod, duration)
    
    return err
}

// Authentication interceptor
func AuthInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    // Skip auth for certain methods
    if info.FullMethod == "/user.v1.UserService/Login" {
        return handler(ctx, req)
    }
    
    // Extract token from metadata
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return nil, status.Error(codes.Unauthenticated, 
            "missing metadata")
    }
    
    tokens := md.Get("authorization")
    if len(tokens) == 0 {
        return nil, status.Error(codes.Unauthenticated, 
            "missing authorization token")
    }
    
    // Validate token
    userID, err := validateToken(tokens[0])
    if err != nil {
        return nil, status.Error(codes.Unauthenticated, 
            "invalid token")
    }
    
    // Add user ID to context
    ctx = context.WithValue(ctx, "userID", userID)
    
    return handler(ctx, req)
}

// Rate limiting interceptor
func RateLimitInterceptor(limiter *rate.Limiter) grpc.UnaryServerInterceptor {
    return func(
        ctx context.Context,
        req interface{},
        info *grpc.UnaryServerInfo,
        handler grpc.UnaryHandler,
    ) (interface{}, error) {
        if !limiter.Allow() {
            return nil, status.Error(codes.ResourceExhausted,
                "rate limit exceeded")
        }
        
        return handler(ctx, req)
    }
}

// Aplicar interceptors
func NewServer() *grpc.Server {
    return grpc.NewServer(
        grpc.ChainUnaryInterceptor(
            LoggingUnaryInterceptor,
            AuthInterceptor,
            RateLimitInterceptor(rate.NewLimiter(100, 1000)),
        ),
        grpc.StreamInterceptor(LoggingStreamInterceptor),
    )
}
```

### Client Interceptors

```go
// Retry interceptor
func RetryUnaryInterceptor(maxRetries int) grpc.UnaryClientInterceptor {
    return func(
        ctx context.Context,
        method string,
        req, reply interface{},
        cc *grpc.ClientConn,
        invoker grpc.UnaryInvoker,
        opts ...grpc.CallOption,
    ) error {
        var lastErr error
        
        for i := 0; i <= maxRetries; i++ {
            err := invoker(ctx, method, req, reply, cc, opts...)
            if err == nil {
                return nil
            }
            
            lastErr = err
            code := status.Code(err)
            
            // Only retry on certain errors
            if code == codes.Unavailable || code == codes.DeadlineExceeded {
                if i < maxRetries {
                    time.Sleep(time.Duration(i) * time.Second)
                    continue
                }
            }
            
            return err
        }
        
        return lastErr
    }
}

// Timeout interceptor
func TimeoutUnaryInterceptor(timeout time.Duration) grpc.UnaryClientInterceptor {
    return func(
        ctx context.Context,
        method string,
        req, reply interface{},
        cc *grpc.ClientConn,
        invoker grpc.UnaryInvoker,
        opts ...grpc.CallOption,
    ) error {
        ctx, cancel := context.WithTimeout(ctx, timeout)
        defer cancel()
        
        return invoker(ctx, method, req, reply, cc, opts...)
    }
}
```

## Service Discovery

### Consul Integration

```go
import (
    "github.com/hashicorp/consul/api"
)

type ConsulRegistry struct {
    client *api.Client
}

func NewConsulRegistry(address string) (*ConsulRegistry, error) {
    config := api.DefaultConfig()
    config.Address = address
    
    client, err := api.NewClient(config)
    if err != nil {
        return nil, err
    }
    
    return &ConsulRegistry{client: client}, nil
}

// Register service
func (r *ConsulRegistry) Register(serviceName, address string, 
    port int) error {
    
    return r.client.Agent().ServiceRegister(&api.AgentServiceRegistration{
        ID:      fmt.Sprintf("%s-%s-%d", serviceName, address, port),
        Name:    serviceName,
        Address: address,
        Port:    port,
        Check: &api.AgentServiceCheck{
            GRPC:     fmt.Sprintf("%s:%d", address, port),
            Interval: "10s",
            Timeout:  "2s",
        },
    })
}

// Discover services
func (r *ConsulRegistry) Discover(serviceName string) ([]string, error) {
    services, _, err := r.client.Health().Service(serviceName, "", 
        true, nil)
    if err != nil {
        return nil, err
    }
    
    var addresses []string
    for _, service := range services {
        addr := fmt.Sprintf("%s:%d", 
            service.Service.Address, 
            service.Service.Port)
        addresses = append(addresses, addr)
    }
    
    return addresses, nil
}

// Client-side load balancing
func NewServiceClient(registry *ConsulRegistry, 
    serviceName string) (*grpc.ClientConn, error) {
    
    addresses, err := registry.Discover(serviceName)
    if err != nil {
        return nil, err
    }
    
    if len(addresses) == 0 {
        return nil, fmt.Errorf("no instances found for %s", serviceName)
    }
    
    // Round-robin load balancing
    return grpc.Dial(
        fmt.Sprintf("consul:///%s", serviceName),
        grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
}
```

## Health Checking

```protobuf
syntax = "proto3";

package grpc.health.v1;

service Health {
  rpc Check(HealthCheckRequest) returns (HealthCheckResponse);
  rpc Watch(HealthCheckRequest) returns (stream HealthCheckResponse);
}

message HealthCheckRequest {
  string service = 1;
}

message HealthCheckResponse {
  enum ServingStatus {
    UNKNOWN = 0;
    SERVING = 1;
    NOT_SERVING = 2;
    SERVICE_UNKNOWN = 3;
  }
  ServingStatus status = 1;
}
```

### Health Server Implementation

```go
import (
    "google.golang.org/grpc/health"
    "google.golang.org/grpc/health/grpc_health_v1"
)

func setupHealthCheck(s *grpc.Server) {
    healthServer := health.NewServer()
    grpc_health_v1.RegisterHealthServer(s, healthServer)
    
    // Set service status
    healthServer.SetServingStatus("user.v1.UserService", 
        grpc_health_v1.HealthCheckResponse_SERVING)
}
```

## Metrics and Monitoring

```go
import (
    grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

// Custom metrics
var (
    userCreated = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "users_created_total",
            Help: "Total number of users created",
        },
        []string{"role"},
    )
    
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "grpc_request_duration_seconds",
            Help:    "gRPC request duration",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method"},
    )
)

func init() {
    prometheus.MustRegister(userCreated)
    prometheus.MustRegister(requestDuration)
}

// Metrics interceptor
func MetricsInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    timer := prometheus.NewTimer(
        requestDuration.WithLabelValues(info.FullMethod))
    defer timer.ObserveDuration()
    
    return handler(ctx, req)
}

// Setup server with metrics
func NewServerWithMetrics() *grpc.Server {
    // Enable gRPC metrics
    grpc_prometheus.EnableHandlingTimeHistogram()
    
    s := grpc.NewServer(
        grpc.StreamInterceptor(
            grpc_prometheus.StreamServerInterceptor),
        grpc.UnaryInterceptor(
            grpc_prometheus.UnaryServerInterceptor),
    )
    
    // Register Prometheus metrics
    grpc_prometheus.Register(s)
    
    // Start Prometheus HTTP server
    go func() {
        http.Handle("/metrics", promhttp.Handler())
        http.ListenAndServe(":2112", nil)
    }()
    
    return s
}
```

## TLS/SSL Security

```go
// Server with TLS
func NewSecureServer(certFile, keyFile string) (*grpc.Server, error) {
    creds, err := credentials.NewServerTLSFromFile(certFile, keyFile)
    if err != nil {
        return nil, err
    }
    
    return grpc.NewServer(grpc.Creds(creds)), nil
}

// Client with TLS
func NewSecureClient(address, caFile string) (*grpc.ClientConn, error) {
    creds, err := credentials.NewClientTLSFromFile(caFile, "")
    if err != nil {
        return nil, err
    }
    
    return grpc.Dial(address, grpc.WithTransportCredentials(creds))
}

// Mutual TLS
func NewMutualTLSServer(certFile, keyFile, caFile string) (*grpc.Server, error) {
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        return nil, err
    }
    
    ca, err := os.ReadFile(caFile)
    if err != nil {
        return nil, err
    }
    
    certPool := x509.NewCertPool()
    if !certPool.AppendCertsFromPEM(ca) {
        return nil, fmt.Errorf("failed to add CA certificate")
    }
    
    creds := credentials.NewTLS(&tls.Config{
        Certificates: []tls.Certificate{cert},
        ClientAuth:   tls.RequireAndVerifyClientCert,
        ClientCAs:    certPool,
    })
    
    return grpc.NewServer(grpc.Creds(creds)), nil
}
```

## Gateway REST/gRPC

```go
import (
    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

func runGateway(grpcAddress, httpAddress string) error {
    ctx := context.Background()
    mux := runtime.NewServeMux(
        runtime.WithMetadata(func(ctx context.Context, 
            r *http.Request) metadata.MD {
            // Forward headers
            md := metadata.New(map[string]string{
                "authorization": r.Header.Get("Authorization"),
            })
            return md
        }),
    )
    
    opts := []grpc.DialOption{
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    }
    
    err := userv1.RegisterUserServiceHandlerFromEndpoint(
        ctx, mux, grpcAddress, opts)
    if err != nil {
        return err
    }
    
    return http.ListenAndServe(httpAddress, mux)
}
```