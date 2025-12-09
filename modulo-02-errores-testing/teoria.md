# Módulo 2: Manejo de Errores y Testing

## Filosofía de Errores en Go

En Go, los errores son valores, no excepciones. Esto significa que:
- No hay try/catch/finally
- Los errores se devuelven explícitamente
- Se verifican inmediatamente después de cada operación

## El tipo error

### Interface error básica
```go
type error interface {
    Error() string
}
```

### Creando errores simples
```go
import "errors"

// Error simple
err := errors.New("algo salió mal")

// Error con formato
err := fmt.Errorf("usuario %s no encontrado", username)
```

## Patrones de Manejo de Errores

### 1. Patrón básico if err != nil
```go
result, err := someFunction()
if err != nil {
    return nil, err  // Propagar el error
}
// Continuar con result
```

### 2. Wrap de errores (Go 1.13+)
```go
import "fmt"

func processFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return fmt.Errorf("processFile: %w", err)
    }
    defer file.Close()
    // ...
}

// Verificar errores wrapped
if errors.Is(err, os.ErrNotExist) {
    // Manejar archivo no encontrado
}
```

### 3. Errores personalizados
```go
// Error personalizado con información adicional
type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// Uso
func validateAge(age int) error {
    if age < 0 {
        return &ValidationError{
            Field:   "age",
            Value:   age,
            Message: "age cannot be negative",
        }
    }
    return nil
}
```

### 4. Sentinel Errors
```go
// Definir errores conocidos
var (
    ErrNotFound     = errors.New("item not found")
    ErrUnauthorized = errors.New("unauthorized access")
    ErrInvalidInput = errors.New("invalid input")
)

// Uso
func findUser(id string) (*User, error) {
    if id == "" {
        return nil, ErrInvalidInput
    }
    
    user, exists := users[id]
    if !exists {
        return nil, ErrNotFound
    }
    
    return user, nil
}
```

### 5. Error Groups
```go
import "golang.org/x/sync/errgroup"

func processFiles(files []string) error {
    g := new(errgroup.Group)
    
    for _, file := range files {
        file := file // Capturar variable del loop
        g.Go(func() error {
            return processFile(file)
        })
    }
    
    // Espera y retorna el primer error
    return g.Wait()
}
```

## Testing en Go

### Estructura básica de tests
```go
// archivo: calculator_test.go
package calculator

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    expected := 5
    
    if result != expected {
        t.Errorf("Add(2, 3) = %d; want %d", result, expected)
    }
}
```

### Table-driven tests
```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -1, -1, -2},
        {"zero", 0, 5, 5},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", 
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### Testing con interfaces y mocks
```go
// Interface para testing
type UserRepository interface {
    GetUser(id string) (*User, error)
    SaveUser(user *User) error
}

// Mock implementation
type MockUserRepository struct {
    users map[string]*User
    err   error
}

func (m *MockUserRepository) GetUser(id string) (*User, error) {
    if m.err != nil {
        return nil, m.err
    }
    return m.users[id], nil
}

func (m *MockUserRepository) SaveUser(user *User) error {
    if m.err != nil {
        return m.err
    }
    m.users[user.ID] = user
    return nil
}

// Test usando el mock
func TestUserService(t *testing.T) {
    mockRepo := &MockUserRepository{
        users: make(map[string]*User),
    }
    
    service := NewUserService(mockRepo)
    
    user := &User{ID: "123", Name: "John"}
    err := service.CreateUser(user)
    
    if err != nil {
        t.Errorf("CreateUser failed: %v", err)
    }
}
```

### Subtests y test helpers
```go
// Test helper
func assertNoError(t testing.TB, err error) {
    t.Helper() // Marca esta función como helper
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
}

func assertEqual(t testing.TB, got, want interface{}) {
    t.Helper()
    if got != want {
        t.Errorf("got %v, want %v", got, want)
    }
}

// Uso en tests
func TestComplexOperation(t *testing.T) {
    t.Run("setup", func(t *testing.T) {
        data, err := setupTestData()
        assertNoError(t, err)
        
        t.Run("process", func(t *testing.T) {
            result, err := process(data)
            assertNoError(t, err)
            assertEqual(t, result.Status, "completed")
        })
    })
}
```

## Benchmarking

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}

// Benchmark con setup
func BenchmarkComplexOperation(b *testing.B) {
    // Setup fuera del loop
    data := generateTestData()
    
    b.ResetTimer() // Reset timer después del setup
    
    for i := 0; i < b.N; i++ {
        process(data)
    }
}

// Benchmark paralelo
func BenchmarkParallel(b *testing.B) {
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            expensiveOperation()
        }
    })
}
```

## Testing HTTP Handlers

```go
import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHealthHandler(t *testing.T) {
    // Crear request
    req, err := http.NewRequest("GET", "/health", nil)
    if err != nil {
        t.Fatal(err)
    }
    
    // Crear ResponseRecorder
    rr := httptest.NewRecorder()
    handler := http.HandlerFunc(HealthHandler)
    
    // Ejecutar handler
    handler.ServeHTTP(rr, req)
    
    // Verificar status code
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    
    // Verificar body
    expected := `{"status":"ok"}`
    if rr.Body.String() != expected {
        t.Errorf("handler returned unexpected body: got %v want %v",
            rr.Body.String(), expected)
    }
}
```

## Coverage

```bash
# Ejecutar tests con coverage
go test -cover

# Generar reporte de coverage
go test -coverprofile=coverage.out
go tool cover -html=coverage.out

# Coverage por función
go test -coverprofile=coverage.out -coverpkg=./...
go tool cover -func=coverage.out
```

## Testing de integración

```go
// +build integration

package database

import (
    "testing"
    "database/sql"
)

func TestDatabaseIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }
    
    db, err := sql.Open("postgres", getTestDBURL())
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()
    
    // Tests contra base de datos real
}
```

## Testify - Framework de testing popular

```bash
go get github.com/stretchr/testify
```

```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/stretchr/testify/mock"
)

// Assertions
func TestWithTestify(t *testing.T) {
    assert.Equal(t, 5, Add(2, 3))
    assert.NotNil(t, somePointer)
    assert.NoError(t, err)
    
    // require detiene el test si falla
    require.NoError(t, criticalOperation())
}

// Mocking
type MockService struct {
    mock.Mock
}

func (m *MockService) GetData(id string) (string, error) {
    args := m.Called(id)
    return args.String(0), args.Error(1)
}

func TestWithMock(t *testing.T) {
    mockService := new(MockService)
    mockService.On("GetData", "123").Return("test data", nil)
    
    // Usar el mock
    data, err := mockService.GetData("123")
    
    assert.NoError(t, err)
    assert.Equal(t, "test data", data)
    mockService.AssertExpectations(t)
}
```

## Best Practices

### 1. Nombres de tests descriptivos
```go
// Malo
func TestUser(t *testing.T) {}

// Bueno
func TestUser_Create_WithValidData_ReturnsNoError(t *testing.T) {}
```

### 2. Setup y Teardown
```go
func TestMain(m *testing.M) {
    // Setup global
    setupDatabase()
    
    // Run tests
    code := m.Run()
    
    // Teardown
    cleanupDatabase()
    
    os.Exit(code)
}
```

### 3. Test fixtures
```go
func loadFixture(t *testing.T, filename string) []byte {
    t.Helper()
    data, err := os.ReadFile(filepath.Join("testdata", filename))
    if err != nil {
        t.Fatal(err)
    }
    return data
}
```

### 4. Golden files
```go
func TestGenerateReport(t *testing.T) {
    report := GenerateReport(testData)
    
    golden := filepath.Join("testdata", "report.golden")
    if *update {
        os.WriteFile(golden, report, 0644)
    }
    
    expected, _ := os.ReadFile(golden)
    assert.Equal(t, string(expected), string(report))
}
```