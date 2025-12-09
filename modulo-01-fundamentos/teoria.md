# Módulo 1: Fundamentos de Go y Sintaxis Avanzada

## Structs, Interfaces y Embedding

### Structs
Los structs en Go son tipos de datos que agrupan campos relacionados.

```go
type User struct {
    ID        int
    Name      string
    Email     string
    CreatedAt time.Time
}
```

### Métodos
Go no tiene clases, pero puedes definir métodos en tipos:

```go
func (u *User) FullInfo() string {
    return fmt.Sprintf("User: %s (%s)", u.Name, u.Email)
}
```

### Interfaces
Las interfaces definen comportamientos. Son implementadas implícitamente:

```go
type Writer interface {
    Write([]byte) (int, error)
}

type Logger struct{}

func (l *Logger) Write(p []byte) (int, error) {
    fmt.Println("Log:", string(p))
    return len(p), nil
}
```

### Embedding (Composición)
Go favorece la composición sobre la herencia:

```go
type Person struct {
    Name string
    Age  int
}

type Employee struct {
    Person     // Embedding
    Department string
    Salary     float64
}
```

## Punteros y Gestión de Memoria

### Punteros
Los punteros almacenan direcciones de memoria:

```go
x := 42
p := &x    // p es un puntero a x
fmt.Println(*p) // 42 (dereferencia)
*p = 100   // modifica x a través del puntero
```

### Cuándo usar punteros:
1. Para modificar el receptor en métodos
2. Para evitar copias de estructuras grandes
3. Para valores opcionales (nil)

```go
// Método con receptor de valor (no modifica el original)
func (u User) SetName(name string) {
    u.Name = name // no afecta al User original
}

// Método con receptor de puntero (modifica el original)
func (u *User) SetNamePtr(name string) {
    u.Name = name // sí modifica el User original
}
```

## Generics (Go 1.18+)

Los generics permiten escribir código reutilizable con tipos parametrizados:

```go
// Función genérica
func Filter[T any](slice []T, predicate func(T) bool) []T {
    var result []T
    for _, v := range slice {
        if predicate(v) {
            result = append(result, v)
        }
    }
    return result
}

// Tipo genérico
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
    var zero T
    if len(s.items) == 0 {
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}
```

### Constraints
Puedes restringir los tipos genéricos:

```go
type Number interface {
    ~int | ~int32 | ~int64 | ~float32 | ~float64
}

func Sum[T Number](values []T) T {
    var sum T
    for _, v := range values {
        sum += v
    }
    return sum
}
```

## Manejo de Dependencias con Go Modules

```bash
# Inicializar módulo
go mod init github.com/usuario/proyecto

# Agregar dependencias
go get github.com/gin-gonic/gin

# Limpiar dependencias no usadas
go mod tidy

# Descargar dependencias
go mod download
```

## Defer, Panic y Recover

### Defer
Ejecuta una función al finalizar la función actual:

```go
func ReadFile(filename string) ([]byte, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, err
    }
    defer file.Close() // se ejecuta al salir de la función
    
    return io.ReadAll(file)
}
```

### Panic y Recover
Para manejo de errores excepcionales:

```go
func SafeOperation() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from panic:", r)
        }
    }()
    
    panic("algo salió mal")
}
```

## Type Assertions y Type Switches

```go
// Type assertion
var i interface{} = "hello"
s, ok := i.(string)
if ok {
    fmt.Println("String value:", s)
}

// Type switch
switch v := i.(type) {
case string:
    fmt.Println("String:", v)
case int:
    fmt.Println("Int:", v)
default:
    fmt.Println("Unknown type")
}
```