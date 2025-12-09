# Módulo 3: Concurrencia y Goroutines

## Introducción a la Concurrencia en Go

Go fue diseñado desde el principio con concurrencia en mente. Las goroutines y channels son las primitivas principales para manejar concurrencia de manera elegante y eficiente.

## Goroutines

Las goroutines son funciones que se ejecutan concurrentemente con otras funciones. Son mucho más livianas que los threads del sistema operativo.

### Creando Goroutines

```go
// Función normal
func sayHello(name string) {
    fmt.Printf("Hello, %s!\n", name)
}

// Ejecutar como goroutine
go sayHello("World")

// Con función anónima
go func() {
    fmt.Println("Running in a goroutine")
}()
```

### Características de las Goroutines

1. **Livianas**: ~2KB de stack inicial (vs MB para threads OS)
2. **Managed**: El runtime de Go las gestiona
3. **Multiplexadas**: M:N scheduling (M goroutines en N threads OS)

## Channels

Los channels son el mecanismo principal para comunicación entre goroutines.

### Tipos de Channels

```go
// Channel sin buffer
ch := make(chan int)

// Channel con buffer
ch := make(chan int, 10)

// Channel de solo envío
var sendOnly chan<- int = ch

// Channel de solo recepción
var recvOnly <-chan int = ch
```

### Operaciones con Channels

```go
// Enviar valor
ch <- 42

// Recibir valor
value := <-ch

// Recibir con verificación
value, ok := <-ch
if !ok {
    // Channel cerrado
}

// Cerrar channel
close(ch)
```

### Select Statement

```go
select {
case msg1 := <-ch1:
    fmt.Println("Received from ch1:", msg1)
case msg2 := <-ch2:
    fmt.Println("Received from ch2:", msg2)
case ch3 <- "hello":
    fmt.Println("Sent to ch3")
case <-time.After(1 * time.Second):
    fmt.Println("Timeout")
default:
    fmt.Println("No channel ready")
}
```

## Patrones de Concurrencia

### 1. Worker Pool

```go
func workerPool(jobs <-chan int, results chan<- int, workerID int) {
    for job := range jobs {
        fmt.Printf("Worker %d processing job %d\n", workerID, job)
        time.Sleep(time.Second)
        results <- job * 2
    }
}

func main() {
    jobs := make(chan int, 100)
    results := make(chan int, 100)
    
    // Iniciar workers
    for w := 1; w <= 3; w++ {
        go workerPool(jobs, results, w)
    }
    
    // Enviar trabajos
    for j := 1; j <= 5; j++ {
        jobs <- j
    }
    close(jobs)
    
    // Recoger resultados
    for r := 1; r <= 5; r++ {
        <-results
    }
}
```

### 2. Fan-In / Fan-Out

```go
// Fan-out: distribuir trabajo a múltiples workers
func fanOut(in <-chan int, workers int) []<-chan int {
    outs := make([]<-chan int, workers)
    
    for i := 0; i < workers; i++ {
        out := make(chan int)
        outs[i] = out
        
        go func() {
            for val := range in {
                out <- process(val)
            }
            close(out)
        }()
    }
    
    return outs
}

// Fan-in: combinar múltiples channels en uno
func fanIn(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for val := range c {
                out <- val
            }
        }(ch)
    }
    
    go func() {
        wg.Wait()
        close(out)
    }()
    
    return out
}
```

### 3. Pipeline Pattern

```go
// Stage 1: Generar números
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

// Stage 2: Elevar al cuadrado
func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

// Uso del pipeline
numbers := generate(2, 3, 4)
squared := square(numbers)

for result := range squared {
    fmt.Println(result)
}
```

## Sincronización con sync Package

### sync.WaitGroup

```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Printf("Worker %d done\n", id)
    }(i)
}

wg.Wait() // Esperar a que todos terminen
```

### sync.Mutex

```go
type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *Counter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}
```

### sync.RWMutex

```go
type Cache struct {
    mu    sync.RWMutex
    data  map[string]string
}

func (c *Cache) Get(key string) (string, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    val, ok := c.data[key]
    return val, ok
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value
}
```

### sync.Once

```go
var once sync.Once
var instance *Singleton

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

## Context Package

El package context es fundamental para manejar cancelación y timeouts en operaciones concurrentes.

### Tipos de Context

```go
// Context con cancelación
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// Context con deadline
ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(5*time.Second))
defer cancel()

// Context con timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// Context con valores
ctx := context.WithValue(context.Background(), "userID", 123)
```

### Uso de Context

```go
func worker(ctx context.Context, id int) {
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("Worker %d cancelled: %v\n", id, ctx.Err())
            return
        default:
            // Hacer trabajo
            time.Sleep(time.Second)
            fmt.Printf("Worker %d working\n", id)
        }
    }
}

// Uso
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

go worker(ctx, 1)
go worker(ctx, 2)

// Esperar o cancelar manualmente
time.Sleep(5 * time.Second)
```

## Race Conditions y Data Races

### Detectar Data Races

```bash
go run -race main.go
go test -race ./...
```

### Ejemplo de Data Race

```go
// MAL: Data race
var counter int

for i := 0; i < 1000; i++ {
    go func() {
        counter++ // Data race!
    }()
}

// BIEN: Usar atomic
var counter int64

for i := 0; i < 1000; i++ {
    go func() {
        atomic.AddInt64(&counter, 1)
    }()
}
```

## Atomic Operations

```go
import "sync/atomic"

// Operaciones atómicas
var counter int64

atomic.AddInt64(&counter, 1)
atomic.LoadInt64(&counter)
atomic.StoreInt64(&counter, 100)
atomic.SwapInt64(&counter, 200)
atomic.CompareAndSwapInt64(&counter, 200, 300)

// Atomic Value para tipos arbitrarios
var config atomic.Value

config.Store(&Config{Name: "app"})
cfg := config.Load().(*Config)
```

## Errgroup

```go
import "golang.org/x/sync/errgroup"

func fetchURLs(urls []string) error {
    g := new(errgroup.Group)
    
    for _, url := range urls {
        url := url // Capturar variable
        g.Go(func() error {
            return fetchURL(url)
        })
    }
    
    // Espera y retorna el primer error
    return g.Wait()
}

// Con context
ctx := context.Background()
g, ctx := errgroup.WithContext(ctx)
```

## Mejores Prácticas

### 1. No comuniques compartiendo memoria, comparte memoria comunicando
```go
// MAL
var data []int
var mu sync.Mutex

// BIEN
dataCh := make(chan []int)
```

### 2. Las goroutines deben tener un owner
```go
// El creador debe ser responsable de:
// - Cuándo se inicia
// - Cuándo termina
// - Si puede causar panic
```

### 3. Evitar goroutines huérfanas
```go
// MAL
go func() {
    for {
        doWork() // Nunca termina
    }
}()

// BIEN
done := make(chan struct{})
go func() {
    for {
        select {
        case <-done:
            return
        default:
            doWork()
        }
    }
}()
```

### 4. Usar context para propagación de cancelación
```go
func processRequest(ctx context.Context) error {
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    
    resultCh := make(chan Result)
    errCh := make(chan error)
    
    go func() {
        result, err := doExpensiveOperation()
        if err != nil {
            errCh <- err
            return
        }
        resultCh <- result
    }()
    
    select {
    case <-ctx.Done():
        return ctx.Err()
    case err := <-errCh:
        return err
    case result := <-resultCh:
        return processResult(result)
    }
}
```