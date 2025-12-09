# Módulo 4: APIs REST y Middleware

## Introducción

En este módulo aprenderemos a construir APIs REST robustas en Go, implementando middleware para funcionalidades transversales, validación de datos, manejo profesional de errores y mejores prácticas para el diseño de APIs.

## 1. Fundamentos de APIs REST

### 1.1 Principios REST

REST (Representational State Transfer) es un estilo arquitectónico para diseñar servicios web:

```go
// Principios REST aplicados en Go

// 1. Recursos identificados por URIs
// GET /api/v1/users/123
// GET /api/v1/products/abc-def

// 2. Operaciones mediante métodos HTTP
// GET    - Obtener recursos
// POST   - Crear recursos
// PUT    - Actualizar recursos completos
// PATCH  - Actualizar recursos parcialmente
// DELETE - Eliminar recursos

// 3. Representación de recursos (JSON)
type User struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

// 4. Comunicación sin estado
// Cada petición contiene toda la información necesaria
```

### 1.2 Estructura de una API REST

```go
package main

import (
    "encoding/json"
    "net/http"
    "time"
)

// Response representa una respuesta estándar de la API
type Response struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   *ErrorInfo  `json:"error,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorInfo contiene información detallada del error
type ErrorInfo struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details map[string]interface{} `json:"details,omitempty"`
}

// Meta contiene metadatos de la respuesta
type Meta struct {
    Page       int `json:"page,omitempty"`
    PerPage    int `json:"per_page,omitempty"`
    Total      int `json:"total,omitempty"`
    TotalPages int `json:"total_pages,omitempty"`
}

// Helper functions para respuestas
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    
    response := Response{
        Success: status < 400,
        Data:    data,
    }
    
    json.NewEncoder(w).Encode(response)
}

func respondError(w http.ResponseWriter, status int, code, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    
    response := Response{
        Success: false,
        Error: &ErrorInfo{
            Code:    code,
            Message: message,
        },
    }
    
    json.NewEncoder(w).Encode(response)
}
```

## 2. Routing Avanzado

### 2.1 Chi Router

Chi es un router ligero y expresivo para Go:

```go
package main

import (
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
)

func setupRouter() *chi.Mux {
    r := chi.NewRouter()
    
    // Middleware globales
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.RequestID)
    r.Use(middleware.RealIP)
    
    // Versionado de API
    r.Route("/api/v1", func(r chi.Router) {
        // Recursos de usuarios
        r.Route("/users", func(r chi.Router) {
            r.Get("/", listUsers)
            r.Post("/", createUser)
            
            r.Route("/{userID}", func(r chi.Router) {
                r.Use(userContext) // Middleware específico
                r.Get("/", getUser)
                r.Put("/", updateUser)
                r.Delete("/", deleteUser)
                
                // Sub-recursos
                r.Get("/posts", getUserPosts)
            })
        })
        
        // Recursos de productos
        r.Route("/products", func(r chi.Router) {
            r.With(paginate).Get("/", listProducts)
            r.Post("/", createProduct)
        })
    })
    
    return r
}

// Context middleware para cargar usuario
func userContext(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        userID := chi.URLParam(r, "userID")
        
        user, err := getUserByID(userID)
        if err != nil {
            respondError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
            return
        }
        
        ctx := context.WithValue(r.Context(), "user", user)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### 2.2 Grupos de Rutas y Namespaces

```go
// Organización modular de rutas
type Router struct {
    chi.Router
}

func NewRouter() *Router {
    r := chi.NewRouter()
    return &Router{r}
}

func (r *Router) SetupRoutes() {
    // API pública
    r.Route("/api/v1", func(r chi.Router) {
        r.Mount("/auth", authRoutes())
        r.Mount("/public", publicRoutes())
        
        // API protegida
        r.Group(func(r chi.Router) {
            r.Use(AuthMiddleware)
            r.Mount("/users", userRoutes())
            r.Mount("/admin", adminRoutes())
        })
    })
}

func authRoutes() chi.Router {
    r := chi.NewRouter()
    r.Post("/login", handleLogin)
    r.Post("/register", handleRegister)
    r.Post("/refresh", handleRefresh)
    return r
}

func userRoutes() chi.Router {
    r := chi.NewRouter()
    r.Get("/profile", getProfile)
    r.Put("/profile", updateProfile)
    r.Post("/avatar", uploadAvatar)
    return r
}
```

## 3. Middleware

### 3.1 Concepto y Patrón

```go
// Middleware es una función que envuelve un handler
type Middleware func(http.Handler) http.Handler

// Patrón básico de middleware
func ExampleMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Código antes de ejecutar el handler
        start := time.Now()
        
        // Ejecutar el siguiente handler
        next.ServeHTTP(w, r)
        
        // Código después de ejecutar el handler
        duration := time.Since(start)
        log.Printf("Request took %v", duration)
    })
}

// Middleware con configuración
func RateLimitMiddleware(requests int, window time.Duration) Middleware {
    // Inicializar rate limiter
    limiter := rate.NewLimiter(rate.Every(window/time.Duration(requests)), requests)
    
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !limiter.Allow() {
                respondError(w, http.StatusTooManyRequests, 
                    "RATE_LIMIT_EXCEEDED", "Too many requests")
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

### 3.2 Middleware Comunes

```go
// CORS Middleware
func CORSMiddleware(allowedOrigins []string) Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            origin := r.Header.Get("Origin")
            
            for _, allowed := range allowedOrigins {
                if allowed == "*" || allowed == origin {
                    w.Header().Set("Access-Control-Allow-Origin", origin)
                    break
                }
            }
            
            w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
            w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
            
            if r.Method == "OPTIONS" {
                w.WriteHeader(http.StatusOK)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}

// Request ID Middleware
func RequestIDMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        requestID := r.Header.Get("X-Request-ID")
        if requestID == "" {
            requestID = generateRequestID()
        }
        
        ctx := context.WithValue(r.Context(), "requestID", requestID)
        w.Header().Set("X-Request-ID", requestID)
        
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Logging Middleware estructurado
func StructuredLoggingMiddleware(logger *zap.Logger) Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            
            // Wrapped ResponseWriter para capturar status
            wrapped := &responseWriter{ResponseWriter: w}
            
            next.ServeHTTP(wrapped, r)
            
            logger.Info("HTTP Request",
                zap.String("method", r.Method),
                zap.String("path", r.URL.Path),
                zap.Int("status", wrapped.status),
                zap.Duration("duration", time.Since(start)),
                zap.String("request_id", getRequestID(r.Context())),
            )
        })
    }
}

type responseWriter struct {
    http.ResponseWriter
    status int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.status = code
    rw.ResponseWriter.WriteHeader(code)
}
```

### 3.3 Cadena de Middleware

```go
// Middleware chain builder
type MiddlewareChain struct {
    middlewares []Middleware
}

func NewChain(middlewares ...Middleware) *MiddlewareChain {
    return &MiddlewareChain{middlewares: middlewares}
}

func (mc *MiddlewareChain) Then(handler http.Handler) http.Handler {
    for i := len(mc.middlewares) - 1; i >= 0; i-- {
        handler = mc.middlewares[i](handler)
    }
    return handler
}

// Uso
commonMiddleware := NewChain(
    RequestIDMiddleware,
    StructuredLoggingMiddleware(logger),
    RecoverMiddleware,
)

apiMiddleware := NewChain(
    RateLimitMiddleware(100, time.Minute),
    AuthMiddleware,
)

// Aplicar middleware
r.Handle("/api/users", commonMiddleware.Then(apiMiddleware.Then(usersHandler)))
```

## 4. Validación de Datos

### 4.1 Validación con go-playground/validator

```go
import (
    "github.com/go-playground/validator/v10"
)

// Estructuras con tags de validación
type CreateUserRequest struct {
    Name     string `json:"name" validate:"required,min=2,max=100"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8,containsany=!@#$%"`
    Age      int    `json:"age" validate:"required,min=18,max=120"`
    Phone    string `json:"phone" validate:"omitempty,e164"`
}

type UpdateProductRequest struct {
    Name        *string  `json:"name" validate:"omitempty,min=1,max=200"`
    Description *string  `json:"description" validate:"omitempty,max=1000"`
    Price       *float64 `json:"price" validate:"omitempty,min=0"`
    Stock       *int     `json:"stock" validate:"omitempty,min=0"`
}

// Validador personalizado
var validate *validator.Validate

func init() {
    validate = validator.New()
    
    // Registrar validaciones personalizadas
    validate.RegisterValidation("password", validatePassword)
    validate.RegisterValidation("username", validateUsername)
}

func validatePassword(fl validator.FieldLevel) bool {
    password := fl.Field().String()
    
    // Al menos una mayúscula, una minúscula, un número y un carácter especial
    var (
        hasUpper   = regexp.MustCompile(`[A-Z]`).MatchString
        hasLower   = regexp.MustCompile(`[a-z]`).MatchString
        hasNumber  = regexp.MustCompile(`[0-9]`).MatchString
        hasSpecial = regexp.MustCompile(`[!@#~$%^&*()_+{}":;'<>?,./[\]\\-]`).MatchString
    )
    
    return hasUpper(password) && hasLower(password) && 
           hasNumber(password) && hasSpecial(password)
}

// Middleware de validación
func ValidationMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ctx := context.WithValue(r.Context(), "validator", validate)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Helper para validar requests
func validateRequest(r *http.Request, dst interface{}) error {
    if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
        return fmt.Errorf("invalid JSON: %w", err)
    }
    
    validator := r.Context().Value("validator").(*validator.Validate)
    if err := validator.Struct(dst); err != nil {
        return formatValidationErrors(err)
    }
    
    return nil
}

// Formatear errores de validación
func formatValidationErrors(err error) error {
    var errors []string
    
    for _, err := range err.(validator.ValidationErrors) {
        switch err.Tag() {
        case "required":
            errors = append(errors, fmt.Sprintf("%s is required", err.Field()))
        case "email":
            errors = append(errors, fmt.Sprintf("%s must be a valid email", err.Field()))
        case "min":
            errors = append(errors, fmt.Sprintf("%s must be at least %s", err.Field(), err.Param()))
        case "max":
            errors = append(errors, fmt.Sprintf("%s must be at most %s", err.Field(), err.Param()))
        default:
            errors = append(errors, fmt.Sprintf("%s is invalid", err.Field()))
        }
    }
    
    return fmt.Errorf("validation failed: %s", strings.Join(errors, ", "))
}
```

### 4.2 Validación de Query Parameters

```go
// Query parameters con validación
type ListUsersQuery struct {
    Page     int    `query:"page" validate:"min=1"`
    PerPage  int    `query:"per_page" validate:"min=1,max=100"`
    Sort     string `query:"sort" validate:"omitempty,oneof=name email created_at"`
    Order    string `query:"order" validate:"omitempty,oneof=asc desc"`
    Search   string `query:"search" validate:"omitempty,max=100"`
    Status   string `query:"status" validate:"omitempty,oneof=active inactive pending"`
}

func parseAndValidateQuery(r *http.Request, dst interface{}) error {
    // Parser para query parameters
    decoder := schema.NewDecoder()
    decoder.IgnoreUnknownKeys(true)
    
    if err := decoder.Decode(dst, r.URL.Query()); err != nil {
        return fmt.Errorf("invalid query parameters: %w", err)
    }
    
    validator := r.Context().Value("validator").(*validator.Validate)
    if err := validator.Struct(dst); err != nil {
        return formatValidationErrors(err)
    }
    
    return nil
}

// Handler con validación de query
func listUsersHandler(w http.ResponseWriter, r *http.Request) {
    var query ListUsersQuery
    
    // Valores por defecto
    query.Page = 1
    query.PerPage = 20
    query.Order = "asc"
    
    if err := parseAndValidateQuery(r, &query); err != nil {
        respondError(w, http.StatusBadRequest, "INVALID_QUERY", err.Error())
        return
    }
    
    // Usar query validado
    users, total, err := userService.List(ListOptions{
        Page:    query.Page,
        PerPage: query.PerPage,
        Sort:    query.Sort,
        Order:   query.Order,
        Search:  query.Search,
        Status:  query.Status,
    })
    
    if err != nil {
        respondError(w, http.StatusInternalServerError, "LIST_ERROR", "Failed to list users")
        return
    }
    
    respondJSON(w, http.StatusOK, map[string]interface{}{
        "users": users,
        "meta": Meta{
            Page:       query.Page,
            PerPage:    query.PerPage,
            Total:      total,
            TotalPages: (total + query.PerPage - 1) / query.PerPage,
        },
    })
}
```

## 5. Manejo de Errores HTTP

### 5.1 Tipos de Errores

```go
// Error types para la API
type APIError struct {
    Code       string                 `json:"code"`
    Message    string                 `json:"message"`
    StatusCode int                    `json:"-"`
    Details    map[string]interface{} `json:"details,omitempty"`
}

func (e APIError) Error() string {
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Errores predefinidos
var (
    ErrNotFound = APIError{
        Code:       "NOT_FOUND",
        Message:    "Resource not found",
        StatusCode: http.StatusNotFound,
    }
    
    ErrUnauthorized = APIError{
        Code:       "UNAUTHORIZED",
        Message:    "Authentication required",
        StatusCode: http.StatusUnauthorized,
    }
    
    ErrForbidden = APIError{
        Code:       "FORBIDDEN",
        Message:    "Access denied",
        StatusCode: http.StatusForbidden,
    }
    
    ErrValidation = APIError{
        Code:       "VALIDATION_ERROR",
        Message:    "Validation failed",
        StatusCode: http.StatusBadRequest,
    }
    
    ErrInternal = APIError{
        Code:       "INTERNAL_ERROR",
        Message:    "Internal server error",
        StatusCode: http.StatusInternalServerError,
    }
)

// Constructor para errores con detalles
func NewAPIError(code, message string, status int) APIError {
    return APIError{
        Code:       code,
        Message:    message,
        StatusCode: status,
    }
}

func (e APIError) WithDetails(details map[string]interface{}) APIError {
    e.Details = details
    return e
}
```

### 5.2 Error Handler Middleware

```go
// Error handler centralizado
func ErrorHandlerMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Crear un response writer personalizado para capturar errores
        wrapped := &errorResponseWriter{
            ResponseWriter: w,
            request:        r,
        }
        
        defer func() {
            if rec := recover(); rec != nil {
                // Log del panic
                stack := debug.Stack()
                log.Printf("PANIC: %v\n%s", rec, stack)
                
                // Responder con error 500
                handleError(wrapped, ErrInternal)
            }
        }()
        
        next.ServeHTTP(wrapped, r)
    })
}

type errorResponseWriter struct {
    http.ResponseWriter
    request      *http.Request
    wroteHeader  bool
    errorHandled bool
}

func (w *errorResponseWriter) WriteHeader(code int) {
    if !w.wroteHeader {
        w.wroteHeader = true
        w.ResponseWriter.WriteHeader(code)
    }
}

// Handler para errores específicos del dominio
func handleError(w http.ResponseWriter, err error) {
    var apiErr APIError
    
    switch {
    case errors.As(err, &apiErr):
        // Error conocido de la API
        respondWithError(w, apiErr)
        
    case errors.Is(err, context.Canceled):
        // Request cancelado
        respondWithError(w, NewAPIError("REQUEST_CANCELED", 
            "Request was canceled", http.StatusRequestTimeout))
        
    case errors.Is(err, sql.ErrNoRows):
        // No se encontraron registros
        respondWithError(w, ErrNotFound)
        
    default:
        // Error desconocido
        log.Printf("Unhandled error: %+v", err)
        respondWithError(w, ErrInternal)
    }
}

func respondWithError(w http.ResponseWriter, err APIError) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(err.StatusCode)
    
    response := Response{
        Success: false,
        Error: &ErrorInfo{
            Code:    err.Code,
            Message: err.Message,
            Details: err.Details,
        },
    }
    
    json.NewEncoder(w).Encode(response)
}
```

### 5.3 Problem Details (RFC 7807)

```go
// Problem Details implementation
type ProblemDetails struct {
    Type     string                 `json:"type"`
    Title    string                 `json:"title"`
    Status   int                    `json:"status"`
    Detail   string                 `json:"detail"`
    Instance string                 `json:"instance"`
    Extensions map[string]interface{} `json:"-"`
}

func (pd ProblemDetails) MarshalJSON() ([]byte, error) {
    type Alias ProblemDetails
    data := make(map[string]interface{})
    
    // Marshal campos estándar
    temp := Alias(pd)
    standard, _ := json.Marshal(temp)
    json.Unmarshal(standard, &data)
    
    // Agregar extensiones
    for k, v := range pd.Extensions {
        data[k] = v
    }
    
    return json.Marshal(data)
}

// Factory para Problem Details
func NewProblemDetails(problemType, title string, status int) *ProblemDetails {
    return &ProblemDetails{
        Type:       "https://example.com/probs/" + problemType,
        Title:      title,
        Status:     status,
        Extensions: make(map[string]interface{}),
    }
}

func (pd *ProblemDetails) WithDetail(detail string) *ProblemDetails {
    pd.Detail = detail
    return pd
}

func (pd *ProblemDetails) WithInstance(instance string) *ProblemDetails {
    pd.Instance = instance
    return pd
}

func (pd *ProblemDetails) WithExtension(key string, value interface{}) *ProblemDetails {
    pd.Extensions[key] = value
    return pd
}

// Uso en handlers
func handleValidationError(w http.ResponseWriter, r *http.Request, errors []ValidationError) {
    problem := NewProblemDetails("validation-error", "Your request parameters didn't validate", 400).
        WithInstance(r.URL.Path).
        WithExtension("errors", errors)
    
    w.Header().Set("Content-Type", "application/problem+json")
    w.WriteHeader(problem.Status)
    json.NewEncoder(w).Encode(problem)
}
```

## 6. Mejores Prácticas

### 6.1 Versionado de API

```go
// Estrategias de versionado

// 1. Versionado en URL
r.Route("/api/v1", func(r chi.Router) {
    r.Mount("/users", v1.UserRoutes())
})

r.Route("/api/v2", func(r chi.Router) {
    r.Mount("/users", v2.UserRoutes())
})

// 2. Versionado por header
func VersionMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        version := r.Header.Get("API-Version")
        if version == "" {
            version = "v1" // Versión por defecto
        }
        
        ctx := context.WithValue(r.Context(), "apiVersion", version)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// 3. Versionado por Accept header
func ContentNegotiationMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        accept := r.Header.Get("Accept")
        
        var version string
        if strings.Contains(accept, "application/vnd.api+json;version=2") {
            version = "v2"
        } else {
            version = "v1"
        }
        
        ctx := context.WithValue(r.Context(), "apiVersion", version)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### 6.2 Paginación

```go
// Paginación estándar
type PaginationParams struct {
    Page     int `json:"page"`
    PerPage  int `json:"per_page"`
    Total    int `json:"total"`
    LastPage int `json:"last_page"`
}

func (p *PaginationParams) Offset() int {
    return (p.Page - 1) * p.PerPage
}

func (p *PaginationParams) Validate() error {
    if p.Page < 1 {
        p.Page = 1
    }
    if p.PerPage < 1 || p.PerPage > 100 {
        p.PerPage = 20
    }
    return nil
}

// Middleware de paginación
func PaginationMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        page, _ := strconv.Atoi(r.URL.Query().Get("page"))
        perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
        
        params := &PaginationParams{
            Page:    page,
            PerPage: perPage,
        }
        params.Validate()
        
        ctx := context.WithValue(r.Context(), "pagination", params)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Response con Links header
func respondWithPagination(w http.ResponseWriter, data interface{}, p *PaginationParams, baseURL string) {
    // Construir Links header
    var links []string
    
    // First
    links = append(links, fmt.Sprintf(`<%s?page=1&per_page=%d>; rel="first"`, baseURL, p.PerPage))
    
    // Previous
    if p.Page > 1 {
        links = append(links, fmt.Sprintf(`<%s?page=%d&per_page=%d>; rel="prev"`, 
            baseURL, p.Page-1, p.PerPage))
    }
    
    // Next
    if p.Page < p.LastPage {
        links = append(links, fmt.Sprintf(`<%s?page=%d&per_page=%d>; rel="next"`, 
            baseURL, p.Page+1, p.PerPage))
    }
    
    // Last
    links = append(links, fmt.Sprintf(`<%s?page=%d&per_page=%d>; rel="last"`, 
        baseURL, p.LastPage, p.PerPage))
    
    w.Header().Set("Link", strings.Join(links, ", "))
    w.Header().Set("X-Total-Count", strconv.Itoa(p.Total))
    
    respondJSON(w, http.StatusOK, data)
}
```

### 6.3 Filtrado y Ordenamiento

```go
// Sistema de filtrado flexible
type FilterParams struct {
    Filters map[string]interface{}
    Sort    []SortField
    Search  string
}

type SortField struct {
    Field string
    Order string // "asc" o "desc"
}

// Parser de filtros
func ParseFilters(r *http.Request) *FilterParams {
    params := &FilterParams{
        Filters: make(map[string]interface{}),
    }
    
    // Parsear query parameters
    for key, values := range r.URL.Query() {
        if len(values) == 0 {
            continue
        }
        
        switch key {
        case "sort":
            params.Sort = parseSortFields(values[0])
        case "search", "q":
            params.Search = values[0]
        case "page", "per_page", "limit", "offset":
            // Ignorar parámetros de paginación
            continue
        default:
            // Filtros específicos
            if strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]") {
                field := key[7 : len(key)-1]
                params.Filters[field] = parseFilterValue(values[0])
            }
        }
    }
    
    return params
}

func parseSortFields(sort string) []SortField {
    var fields []SortField
    
    for _, field := range strings.Split(sort, ",") {
        field = strings.TrimSpace(field)
        if field == "" {
            continue
        }
        
        order := "asc"
        if strings.HasPrefix(field, "-") {
            order = "desc"
            field = field[1:]
        }
        
        fields = append(fields, SortField{
            Field: field,
            Order: order,
        })
    }
    
    return fields
}

// Aplicar filtros en el repositorio
func (r *UserRepository) List(ctx context.Context, params *FilterParams, pagination *PaginationParams) ([]User, int, error) {
    query := r.db.Model(&User{})
    
    // Aplicar filtros
    for field, value := range params.Filters {
        switch field {
        case "status":
            query = query.Where("status = ?", value)
        case "created_after":
            query = query.Where("created_at > ?", value)
        case "created_before":
            query = query.Where("created_at < ?", value)
        default:
            query = query.Where(fmt.Sprintf("%s = ?", field), value)
        }
    }
    
    // Aplicar búsqueda
    if params.Search != "" {
        query = query.Where("name ILIKE ? OR email ILIKE ?", 
            "%"+params.Search+"%", "%"+params.Search+"%")
    }
    
    // Contar total
    var total int64
    query.Count(&total)
    
    // Aplicar ordenamiento
    for _, sort := range params.Sort {
        query = query.Order(fmt.Sprintf("%s %s", sort.Field, sort.Order))
    }
    
    // Aplicar paginación
    var users []User
    err := query.
        Offset(pagination.Offset()).
        Limit(pagination.PerPage).
        Find(&users).Error
    
    return users, int(total), err
}
```

### 6.4 Rate Limiting

```go
// Rate limiter por IP
type IPRateLimiter struct {
    visitors map[string]*rate.Limiter
    mu       sync.RWMutex
    rate     rate.Limit
    burst    int
}

func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
    return &IPRateLimiter{
        visitors: make(map[string]*rate.Limiter),
        rate:     r,
        burst:    b,
    }
}

func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
    i.mu.RLock()
    limiter, exists := i.visitors[ip]
    i.mu.RUnlock()
    
    if !exists {
        i.mu.Lock()
        limiter = rate.NewLimiter(i.rate, i.burst)
        i.visitors[ip] = limiter
        i.mu.Unlock()
    }
    
    return limiter
}

// Cleanup de limiters inactivos
func (i *IPRateLimiter) CleanupStale() {
    for {
        time.Sleep(time.Hour)
        
        i.mu.Lock()
        for ip, limiter := range i.visitors {
            if !limiter.Allow() {
                continue
            }
            delete(i.visitors, ip)
        }
        i.mu.Unlock()
    }
}

// Middleware de rate limiting
func RateLimitMiddleware(limiter *IPRateLimiter) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ip := getClientIP(r)
            l := limiter.GetLimiter(ip)
            
            if !l.Allow() {
                w.Header().Set("Retry-After", "60")
                respondError(w, http.StatusTooManyRequests, 
                    "RATE_LIMIT_EXCEEDED", "Too many requests")
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

## 7. Testing de APIs

### 7.1 Testing de Handlers

```go
// Test helpers
func TestCreateUser(t *testing.T) {
    // Setup
    router := setupTestRouter()
    
    tests := []struct {
        name       string
        payload    interface{}
        wantStatus int
        wantError  string
    }{
        {
            name: "valid user",
            payload: map[string]interface{}{
                "name":     "John Doe",
                "email":    "john@example.com",
                "password": "SecureP@ss123",
                "age":      25,
            },
            wantStatus: http.StatusCreated,
        },
        {
            name: "invalid email",
            payload: map[string]interface{}{
                "name":     "John Doe",
                "email":    "invalid-email",
                "password": "SecureP@ss123",
                "age":      25,
            },
            wantStatus: http.StatusBadRequest,
            wantError:  "email must be a valid email",
        },
        {
            name: "missing required field",
            payload: map[string]interface{}{
                "email":    "john@example.com",
                "password": "SecureP@ss123",
            },
            wantStatus: http.StatusBadRequest,
            wantError:  "name is required",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            body, _ := json.Marshal(tt.payload)
            req := httptest.NewRequest("POST", "/api/v1/users", bytes.NewReader(body))
            req.Header.Set("Content-Type", "application/json")
            
            rec := httptest.NewRecorder()
            router.ServeHTTP(rec, req)
            
            assert.Equal(t, tt.wantStatus, rec.Code)
            
            var response Response
            json.Unmarshal(rec.Body.Bytes(), &response)
            
            if tt.wantError != "" {
                assert.False(t, response.Success)
                assert.Contains(t, response.Error.Message, tt.wantError)
            } else {
                assert.True(t, response.Success)
                assert.NotNil(t, response.Data)
            }
        })
    }
}

// Test de middleware
func TestAuthMiddleware(t *testing.T) {
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        user := r.Context().Value("user").(*User)
        respondJSON(w, http.StatusOK, user)
    })
    
    middleware := AuthMiddleware(handler)
    
    t.Run("valid token", func(t *testing.T) {
        token := generateTestToken("user123")
        req := httptest.NewRequest("GET", "/test", nil)
        req.Header.Set("Authorization", "Bearer "+token)
        
        rec := httptest.NewRecorder()
        middleware.ServeHTTP(rec, req)
        
        assert.Equal(t, http.StatusOK, rec.Code)
    })
    
    t.Run("missing token", func(t *testing.T) {
        req := httptest.NewRequest("GET", "/test", nil)
        
        rec := httptest.NewRecorder()
        middleware.ServeHTTP(rec, req)
        
        assert.Equal(t, http.StatusUnauthorized, rec.Code)
    })
}
```

### 7.2 Integration Testing

```go
// Test de integración completo
type APITestSuite struct {
    suite.Suite
    server *httptest.Server
    client *http.Client
    db     *gorm.DB
}

func (s *APITestSuite) SetupSuite() {
    // Setup database
    s.db = setupTestDB()
    
    // Setup server
    handler := setupRouter(s.db)
    s.server = httptest.NewServer(handler)
    s.client = &http.Client{
        Timeout: time.Second * 10,
    }
}

func (s *APITestSuite) TearDownSuite() {
    s.server.Close()
    s.db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public;")
}

func (s *APITestSuite) SetupTest() {
    // Limpiar datos antes de cada test
    s.db.Exec("TRUNCATE TABLE users, products RESTART IDENTITY CASCADE")
}

func (s *APITestSuite) TestUserFlow() {
    // 1. Registrar usuario
    registerResp := s.makeRequest("POST", "/api/v1/auth/register", map[string]interface{}{
        "name":     "Test User",
        "email":    "test@example.com",
        "password": "SecureP@ss123",
    })
    s.Assert().Equal(http.StatusCreated, registerResp.StatusCode)
    
    var registerData map[string]interface{}
    json.NewDecoder(registerResp.Body).Decode(&registerData)
    token := registerData["data"].(map[string]interface{})["token"].(string)
    
    // 2. Obtener perfil
    profileResp := s.makeAuthRequest("GET", "/api/v1/users/profile", nil, token)
    s.Assert().Equal(http.StatusOK, profileResp.StatusCode)
    
    // 3. Actualizar perfil
    updateResp := s.makeAuthRequest("PUT", "/api/v1/users/profile", map[string]interface{}{
        "name": "Updated Name",
    }, token)
    s.Assert().Equal(http.StatusOK, updateResp.StatusCode)
    
    // 4. Verificar actualización
    verifyResp := s.makeAuthRequest("GET", "/api/v1/users/profile", nil, token)
    var profileData map[string]interface{}
    json.NewDecoder(verifyResp.Body).Decode(&profileData)
    
    user := profileData["data"].(map[string]interface{})
    s.Assert().Equal("Updated Name", user["name"])
}

func (s *APITestSuite) makeRequest(method, path string, body interface{}) *http.Response {
    var reqBody io.Reader
    if body != nil {
        data, _ := json.Marshal(body)
        reqBody = bytes.NewReader(data)
    }
    
    req, _ := http.NewRequest(method, s.server.URL+path, reqBody)
    if body != nil {
        req.Header.Set("Content-Type", "application/json")
    }
    
    resp, _ := s.client.Do(req)
    return resp
}

func (s *APITestSuite) makeAuthRequest(method, path string, body interface{}, token string) *http.Response {
    resp := s.makeRequest(method, path, body)
    resp.Request.Header.Set("Authorization", "Bearer "+token)
    return resp
}

func TestAPISuite(t *testing.T) {
    suite.Run(t, new(APITestSuite))
}
```

## Conclusión

En este módulo hemos cubierto los aspectos fundamentales para construir APIs REST robustas en Go:

1. **Principios REST**: Diseño de recursos, métodos HTTP, y estructura de respuestas
2. **Routing**: Organización modular de rutas con chi router
3. **Middleware**: Implementación de funcionalidades transversales
4. **Validación**: Validación robusta de datos de entrada
5. **Manejo de errores**: Sistema consistente de errores HTTP
6. **Mejores prácticas**: Versionado, paginación, filtrado, y rate limiting
7. **Testing**: Pruebas unitarias e integración

Las APIs REST bien diseñadas son fundamentales para aplicaciones modernas. Los conceptos aprendidos aquí sientan las bases para construir servicios web escalables y mantenibles.

## Recursos Adicionales

- [Chi Router Documentation](https://github.com/go-chi/chi)
- [Go Validator](https://github.com/go-playground/validator)
- [RESTful API Design](https://restfulapi.net/)
- [HTTP API Design Guide](https://geemus.gitbooks.io/http-api-design/content/en/)
- [JSON API Specification](https://jsonapi.org/)