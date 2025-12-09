# Módulo 12: Performance y Profiling

## Introducción

La optimización de performance es crucial para aplicaciones en producción. Go proporciona excelentes herramientas integradas para análisis de rendimiento, profiling y optimización.

## Benchmarking

### Escribiendo Benchmarks

```go
// math_test.go
package math

import (
    "testing"
)

// Benchmark básico
func BenchmarkFibonacci(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Fibonacci(20)
    }
}

// Benchmark con sub-benchmarks
func BenchmarkSort(b *testing.B) {
    sizes := []int{10, 100, 1000, 10000}
    
    for _, size := range sizes {
        b.Run(fmt.Sprintf("size-%d", size), func(b *testing.B) {
            data := generateRandomSlice(size)
            b.ResetTimer() // Reset después del setup
            
            for i := 0; i < b.N; i++ {
                b.StopTimer() // Pausar para setup
                copyData := make([]int, len(data))
                copy(copyData, data)
                b.StartTimer() // Reanudar
                
                sort.Ints(copyData)
            }
        })
    }
}

// Benchmark con diferentes inputs
func BenchmarkStringConcat(b *testing.B) {
    inputs := []struct {
        name string
        n    int
    }{
        {"Small", 10},
        {"Medium", 100},
        {"Large", 1000},
    }
    
    for _, input := range inputs {
        b.Run(input.name, func(b *testing.B) {
            b.Run("Plus", func(b *testing.B) {
                benchmarkStringPlus(b, input.n)
            })
            b.Run("Builder", func(b *testing.B) {
                benchmarkStringBuilder(b, input.n)
            })
            b.Run("Join", func(b *testing.B) {
                benchmarkStringJoin(b, input.n)
            })
        })
    }
}

// Benchmark paralelo
func BenchmarkConcurrentMap(b *testing.B) {
    m := &sync.Map{}
    
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            key := rand.Intn(1000)
            m.Store(key, key*2)
            m.Load(key)
            m.Delete(key)
        }
    })
}

// Reportar métricas adicionales
func BenchmarkAllocations(b *testing.B) {
    b.ReportAllocs() // Reportar allocations
    
    for i := 0; i < b.N; i++ {
        s := make([]string, 0, 100)
        for j := 0; j < 100; j++ {
            s = append(s, "test")
        }
    }
}

// Custom metrics
func BenchmarkThroughput(b *testing.B) {
    data := make([]byte, 1024*1024) // 1MB
    
    b.SetBytes(int64(len(data))) // Reportar MB/s
    b.ResetTimer()
    
    for i := 0; i < b.N; i++ {
        processData(data)
    }
}
```

### Ejecutando Benchmarks

```bash
# Ejecutar todos los benchmarks
go test -bench=.

# Ejecutar benchmark específico
go test -bench=BenchmarkSort

# Con memoria allocations
go test -bench=. -benchmem

# Múltiples iteraciones para estabilidad
go test -bench=. -benchtime=10s

# Comparar resultados
go test -bench=. -count=5 | tee new.txt
benchcmp old.txt new.txt

# Con CPU profiling
go test -bench=. -cpuprofile=cpu.prof
```

## Profiling

### CPU Profiling

```go
// Profiling en aplicación
package main

import (
    "flag"
    "log"
    "os"
    "runtime/pprof"
)

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")

func main() {
    flag.Parse()
    
    if *cpuprofile != "" {
        f, err := os.Create(*cpuprofile)
        if err != nil {
            log.Fatal(err)
        }
        defer f.Close()
        
        if err := pprof.StartCPUProfile(f); err != nil {
            log.Fatal(err)
        }
        defer pprof.StopCPUProfile()
    }
    
    // Tu aplicación aquí
    runApplication()
}

// HTTP profiling endpoint
import _ "net/http/pprof"

func main() {
    go func() {
        log.Println(http.ListenAndServe("localhost:6060", nil))
    }()
    
    // Tu aplicación
}
```

### Memory Profiling

```go
// Memory profile manual
func writeMemProfile(filename string) error {
    f, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer f.Close()
    
    runtime.GC() // Forzar GC para obtener estadísticas precisas
    if err := pprof.WriteHeapProfile(f); err != nil {
        return err
    }
    
    return nil
}

// Memory stats
func printMemStats() {
    var m runtime.MemStats
    runtime.ReadMemStats(&m)
    
    fmt.Printf("Alloc = %v MB\n", m.Alloc / 1024 / 1024)
    fmt.Printf("TotalAlloc = %v MB\n", m.TotalAlloc / 1024 / 1024)
    fmt.Printf("Sys = %v MB\n", m.Sys / 1024 / 1024)
    fmt.Printf("NumGC = %v\n", m.NumGC)
    fmt.Printf("NumGoroutines = %v\n", runtime.NumGoroutine())
}
```

### Análisis con pprof

```bash
# CPU profile
go tool pprof cpu.prof
(pprof) top
(pprof) list functionName
(pprof) web

# Memory profile
go tool pprof mem.prof
(pprof) top -cum
(pprof) list main.
(pprof) svg

# Heap allocations
go tool pprof -alloc_space mem.prof

# Goroutine profile
curl http://localhost:6060/debug/pprof/goroutine > goroutine.prof
go tool pprof goroutine.prof

# Trace
curl http://localhost:6060/debug/pprof/trace?seconds=5 > trace.out
go tool trace trace.out
```

## Execution Tracer

```go
import (
    "os"
    "runtime/trace"
)

func main() {
    f, err := os.Create("trace.out")
    if err != nil {
        panic(err)
    }
    defer f.Close()
    
    err = trace.Start(f)
    if err != nil {
        panic(err)
    }
    defer trace.Stop()
    
    // Tu código aquí
    
    // Regiones personalizadas
    ctx, task := trace.NewTask(context.Background(), "processRequest")
    defer task.End()
    
    trace.WithRegion(ctx, "parseInput", func() {
        parseInput()
    })
    
    trace.WithRegion(ctx, "compute", func() {
        compute()
    })
    
    trace.WithRegion(ctx, "writeOutput", func() {
        writeOutput()
    })
}
```

## Optimizaciones Comunes

### 1. String Operations

```go
// MALO: Concatenación con +
func badStringConcat(n int) string {
    s := ""
    for i := 0; i < n; i++ {
        s += "a"
    }
    return s
}

// BUENO: strings.Builder
func goodStringConcat(n int) string {
    var sb strings.Builder
    sb.Grow(n) // Pre-allocate
    
    for i := 0; i < n; i++ {
        sb.WriteByte('a')
    }
    return sb.String()
}

// Benchmark results:
// BenchmarkBadConcat-8     300     4,379,224 ns/op    53,334,347 B/op    10,000 allocs/op
// BenchmarkGoodConcat-8  50000        28,103 ns/op        24,704 B/op         1 allocs/op
```

### 2. Slice Operations

```go
// MALO: Append sin pre-allocation
func badSliceAppend(n int) []int {
    var s []int
    for i := 0; i < n; i++ {
        s = append(s, i)
    }
    return s
}

// BUENO: Pre-allocation
func goodSliceAppend(n int) []int {
    s := make([]int, 0, n)
    for i := 0; i < n; i++ {
        s = append(s, i)
    }
    return s
}

// MEJOR: Direct indexing cuando el tamaño es conocido
func betterSliceAppend(n int) []int {
    s := make([]int, n)
    for i := 0; i < n; i++ {
        s[i] = i
    }
    return s
}
```

### 3. Map Operations

```go
// Pre-sizing maps
m := make(map[string]int, 1000) // Hint de tamaño

// Verificar existencia sin allocations
if _, ok := m[key]; ok {
    // Key exists
}

// Delete múltiple con clear (Go 1.21+)
clear(m) // Más eficiente que loop con delete
```

### 4. Interface Allocations

```go
// MALO: Boxing frecuente
func sumInterface(values []interface{}) int {
    sum := 0
    for _, v := range values {
        sum += v.(int)
    }
    return sum
}

// BUENO: Tipos concretos
func sumInt(values []int) int {
    sum := 0
    for _, v := range values {
        sum += v
    }
    return sum
}

// Para APIs genéricas, usar type parameters (Go 1.18+)
func Sum[T ~int | ~int32 | ~int64](values []T) T {
    var sum T
    for _, v := range values {
        sum += v
    }
    return sum
}
```

### 5. Goroutine Pools

```go
// MALO: Crear goroutines sin límite
func processBatch(items []Item) {
    for _, item := range items {
        go processItem(item) // Puede crear miles de goroutines
    }
}

// BUENO: Worker pool
func processBatchWithPool(items []Item) {
    const workers = 100
    
    jobs := make(chan Item, len(items))
    var wg sync.WaitGroup
    
    // Start workers
    wg.Add(workers)
    for i := 0; i < workers; i++ {
        go func() {
            defer wg.Done()
            for item := range jobs {
                processItem(item)
            }
        }()
    }
    
    // Send jobs
    for _, item := range items {
        jobs <- item
    }
    close(jobs)
    
    wg.Wait()
}

// MEJOR: sync.Pool para objetos reutilizables
var bufferPool = sync.Pool{
    New: func() interface{} {
        return &bytes.Buffer{}
    },
}

func processWithPool() {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufferPool.Put(buf)
    }()
    
    // Usar buffer
}
```

## Memory Management

### 1. Escape Analysis

```go
// go build -gcflags="-m" para ver escape analysis

// Stack allocation (no escape)
func stackAlloc() int {
    x := 42 // x stays on stack
    return x
}

// Heap allocation (escape)
func heapAlloc() *int {
    x := 42
    return &x // x escapes to heap
}

// Interface escape
func interfaceEscape() {
    x := 42
    fmt.Println(x) // x escapes because fmt.Println takes interface{}
}

// Closure escape
func closureEscape() func() int {
    x := 42
    return func() int {
        return x // x escapes due to closure
    }
}
```

### 2. Reducing Allocations

```go
// Reusar slices
type Buffer struct {
    data []byte
}

func (b *Buffer) Reset() {
    b.data = b.data[:0] // Reusar backing array
}

// Evitar allocations en hot paths
type Stats struct {
    mu    sync.Mutex
    count int64
    sum   int64
}

// MALO: Allocation en cada llamada
func (s *Stats) Add(value int64) {
    s.mu.Lock()
    defer s.mu.Unlock() // defer tiene overhead
    s.count++
    s.sum += value
}

// BUENO: Sin allocations
func (s *Stats) AddOptimized(value int64) {
    s.mu.Lock()
    s.count++
    s.sum += value
    s.mu.Unlock()
}

// Usar atomic cuando sea posible
type AtomicStats struct {
    count int64
    sum   int64
}

func (s *AtomicStats) Add(value int64) {
    atomic.AddInt64(&s.count, 1)
    atomic.AddInt64(&s.sum, value)
}
```

### 3. Memory Alignment

```go
// MALO: Poor alignment (40 bytes)
type BadStruct struct {
    a bool    // 1 byte + 7 padding
    b int64   // 8 bytes
    c bool    // 1 byte + 7 padding
    d int64   // 8 bytes
    e bool    // 1 byte + 7 padding
}

// BUENO: Better alignment (24 bytes)
type GoodStruct struct {
    b int64   // 8 bytes
    d int64   // 8 bytes
    a bool    // 1 byte
    c bool    // 1 byte
    e bool    // 1 byte + 5 padding
}

// Verificar tamaño y alignment
fmt.Println(unsafe.Sizeof(BadStruct{}))  // 40
fmt.Println(unsafe.Sizeof(GoodStruct{})) // 24
```

## Compiler Optimizations

### 1. Inlining

```go
// Función pequeña - será inlined
//go:inline
func add(a, b int) int {
    return a + b
}

// Prevenir inlining
//go:noinline
func doNotInline(a, b int) int {
    return a + b
}

// Verificar inlining
// go build -gcflags="-m=2"
```

### 2. Bounds Check Elimination

```go
// MALO: Bounds check en cada iteración
func sum(s []int) int {
    total := 0
    for i := 0; i < len(s); i++ {
        total += s[i] // bounds check aquí
    }
    return total
}

// BUENO: Sin bounds check
func sumNoBounds(s []int) int {
    total := 0
    for _, v := range s { // range no necesita bounds check
        total += v
    }
    return total
}

// Manual bounds check elimination
func sumManual(s []int) int {
    if len(s) == 0 {
        return 0
    }
    
    total := 0
    // Compiler puede eliminar bounds check en el loop
    for i := 0; i < len(s); i++ {
        total += s[i]
    }
    return total
}
```

## Concurrent Performance

### 1. Lock Contention

```go
// Diagnóstico de contención
import _ "net/http/pprof"

// Ver mutex contention:
// go tool pprof http://localhost:6060/debug/pprof/mutex

// Reducir contención con sharding
type ShardedMap struct {
    shards []*Shard
    hash   func(key string) uint32
}

type Shard struct {
    mu    sync.RWMutex
    items map[string]interface{}
}

func (m *ShardedMap) Get(key string) (interface{}, bool) {
    shard := m.getShard(key)
    shard.mu.RLock()
    val, ok := shard.items[key]
    shard.mu.RUnlock()
    return val, ok
}

func (m *ShardedMap) getShard(key string) *Shard {
    return m.shards[m.hash(key)%uint32(len(m.shards))]
}
```

### 2. Channel Performance

```go
// Buffered channels para reducir sincronización
ch := make(chan int, 100)

// Batch processing
func batchProcessor(in <-chan Item, batchSize int) {
    batch := make([]Item, 0, batchSize)
    timer := time.NewTimer(time.Second)
    
    for {
        select {
        case item := <-in:
            batch = append(batch, item)
            if len(batch) >= batchSize {
                processBatch(batch)
                batch = batch[:0]
                timer.Reset(time.Second)
            }
        case <-timer.C:
            if len(batch) > 0 {
                processBatch(batch)
                batch = batch[:0]
            }
            timer.Reset(time.Second)
        }
    }
}
```

## Real-world Optimization Example

```go
// Antes: 3.2s, 1.5GB memory
func ProcessLogsV1(filename string) (map[string]int, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }
    
    lines := strings.Split(string(data), "\n")
    counts := make(map[string]int)
    
    for _, line := range lines {
        if strings.Contains(line, "ERROR") {
            parts := strings.Split(line, " ")
            if len(parts) > 3 {
                counts[parts[3]]++
            }
        }
    }
    
    return counts, nil
}

// Después: 0.8s, 100MB memory
func ProcessLogsV2(filename string) (map[string]int, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, err
    }
    defer file.Close()
    
    counts := make(map[string]int, 1000) // Pre-size
    scanner := bufio.NewScanner(file)
    buf := make([]byte, 0, 64*1024) // 64KB buffer
    scanner.Buffer(buf, 1024*1024)   // Max 1MB per line
    
    errorBytes := []byte("ERROR")
    
    for scanner.Scan() {
        line := scanner.Bytes()
        if !bytes.Contains(line, errorBytes) {
            continue
        }
        
        // Avoid string allocation
        if start := bytes.IndexByte(line[20:], ' '); start > 0 {
            if end := bytes.IndexByte(line[20+start+1:], ' '); end > 0 {
                key := string(line[20+start+1 : 20+start+1+end])
                counts[key]++
            }
        }
    }
    
    return counts, scanner.Err()
}
```

## Performance Checklist

1. **Measure First**: Siempre perfila antes de optimizar
2. **Allocations**: Minimiza allocations en hot paths
3. **Concurrency**: Usa concurrencia apropiadamente
4. **I/O**: Bufferiza I/O operations
5. **Data Structures**: Elige la estructura correcta
6. **Algorithms**: Complejidad algorítmica importa
7. **Caching**: Cache cálculos costosos
8. **Batching**: Procesa en batches cuando sea posible

## Herramientas Adicionales

```bash
# go-torch para flame graphs
go get github.com/uber/go-torch
go-torch -u http://localhost:6060

# benchstat para análisis estadístico
go get golang.org/x/perf/cmd/benchstat
benchstat old.txt new.txt

# pprof web UI
go tool pprof -http=:8080 cpu.prof
```