# Ejercicio: Sistema de Análisis de Logs de Alto Rendimiento

## Objetivo
Crear un sistema de análisis de logs en tiempo real capaz de procesar millones de líneas por segundo, aplicando todas las técnicas de optimización y profiling aprendidas.

## Descripción del Sistema

El sistema debe procesar logs de múltiples fuentes, extraer métricas, detectar anomalías y generar alertas en tiempo real. Debe ser capaz de:

1. Procesar al menos 1 millón de líneas/segundo
2. Usar menos de 1GB de memoria con 10GB de logs
3. Latencia p99 < 10ms para queries
4. Soportar análisis concurrente de múltiples archivos

## Requisitos Funcionales

### 1. Ingesta de Logs
- Parser de múltiples formatos (Apache, Nginx, JSON, custom)
- Streaming desde archivos, TCP, UDP
- Deduplicación de logs
- Timestamp parsing eficiente

### 2. Procesamiento
- Extracción de campos estructurados
- Agregación de métricas (count, sum, avg, percentiles)
- Detección de patrones y anomalías
- Correlación de eventos

### 3. Almacenamiento
- Índices en memoria para búsqueda rápida
- Compresión de datos históricos
- Rotación automática de datos antiguos
- Persistencia opcional a disco

### 4. Consultas
- Query DSL simple pero poderoso
- Búsqueda full-text optimizada
- Agregaciones en tiempo real
- Export de resultados

### 5. Monitoreo
- Métricas de performance en tiempo real
- Alertas basadas en umbrales
- Dashboard de sistema
- Export de métricas a Prometheus

## Requisitos Técnicos

### 1. Performance
- Zero-copy parsing donde sea posible
- Memory pools para reducir GC
- Lock-free data structures
- SIMD operations para parsing

### 2. Concurrencia
- Pipeline pattern para procesamiento
- Work stealing para balance de carga
- Sharding para reducir contención
- Batch processing

### 3. Optimización
- Custom allocators
- Unsafe operations donde sea necesario
- Compiler directives optimization
- Profile-guided optimization

## Estructura del Proyecto

```
ejercicio/
├── cmd/
│   ├── loganalyzer/
│   │   └── main.go
│   ├── benchmark/
│   │   └── main.go
│   └── profiler/
│       └── main.go
├── internal/
│   ├── parser/
│   │   ├── interface.go
│   │   ├── apache.go
│   │   ├── nginx.go
│   │   ├── json.go
│   │   └── fast_parser.go
│   ├── index/
│   │   ├── inverted.go
│   │   ├── timeseries.go
│   │   └── bloom_filter.go
│   ├── aggregator/
│   │   ├── counter.go
│   │   ├── histogram.go
│   │   └── percentile.go
│   ├── storage/
│   │   ├── memory.go
│   │   ├── disk.go
│   │   └── compress.go
│   ├── query/
│   │   ├── parser.go
│   │   ├── executor.go
│   │   └── optimizer.go
│   └── pipeline/
│       ├── stage.go
│       ├── ingester.go
│       ├── processor.go
│       └── writer.go
├── pkg/
│   ├── pool/
│   │   ├── bytes.go
│   │   └── objects.go
│   ├── unsafe/
│   │   ├── string.go
│   │   └── slice.go
│   ├── simd/
│   │   └── search.go
│   └── metrics/
│       └── collector.go
├── bench/
│   ├── parser_test.go
│   ├── index_test.go
│   └── e2e_test.go
├── testdata/
│   ├── logs/
│   └── queries/
├── Makefile
└── README.md
```

## Implementación Base

### Parser de Alto Rendimiento

```go
// Zero-copy parser
type FastParser struct {
    bufferPool *sync.Pool
    patterns   []CompiledPattern
}

type CompiledPattern struct {
    regex    *regexp.Regexp
    fields   []string
    offsets  []int // Pre-calculated offsets for common formats
}

func (p *FastParser) Parse(data []byte) (*LogEntry, error) {
    // Avoid string allocation
    entry := &LogEntry{
        Raw: data, // Keep reference, don't copy
    }
    
    // Fast path for common formats
    if len(data) > 20 && data[0] == '[' {
        return p.parseJSON(data, entry)
    }
    
    // Use unsafe string conversion
    line := unsafeString(data)
    
    // Find pattern match
    for _, pattern := range p.patterns {
        if matches := pattern.regex.FindStringSubmatch(line); matches != nil {
            return p.extractFields(matches, pattern, entry)
        }
    }
    
    return nil, ErrUnknownFormat
}

// Unsafe string conversion (no allocation)
func unsafeString(b []byte) string {
    return *(*string)(unsafe.Pointer(&b))
}

// SIMD-accelerated search
func findNewlines(data []byte) []int {
    // Use SIMD instructions to find newlines
    return simd.FindByte(data, '\n')
}
```

### Memory Pool Implementation

```go
type BytesPool struct {
    pools []*sync.Pool
}

func NewBytesPool() *BytesPool {
    p := &BytesPool{
        pools: make([]*sync.Pool, 20), // 2^0 to 2^19 bytes
    }
    
    for i := range p.pools {
        size := 1 << i
        p.pools[i] = &sync.Pool{
            New: func() interface{} {
                b := make([]byte, size)
                return &b
            },
        }
    }
    
    return p
}

func (p *BytesPool) Get(size int) []byte {
    if size <= 0 {
        return nil
    }
    
    // Find appropriate pool
    i := bits.Len64(uint64(size-1))
    if i >= len(p.pools) {
        return make([]byte, size)
    }
    
    buf := p.pools[i].Get().(*[]byte)
    return (*buf)[:size]
}

func (p *BytesPool) Put(buf []byte) {
    size := cap(buf)
    i := bits.Len64(uint64(size-1))
    if i >= len(p.pools) {
        return
    }
    
    p.pools[i].Put(&buf)
}
```

### Lock-free Counter

```go
type LockFreeCounter struct {
    counters []atomic.Uint64
    n        int
}

func NewLockFreeCounter() *LockFreeCounter {
    n := runtime.NumCPU()
    return &LockFreeCounter{
        counters: make([]atomic.Uint64, n*16), // Avoid false sharing
        n:        n,
    }
}

func (c *LockFreeCounter) Inc() {
    id := procPin() % c.n
    c.counters[id*16].Add(1)
    procUnpin()
}

func (c *LockFreeCounter) Value() uint64 {
    var sum uint64
    for i := 0; i < c.n; i++ {
        sum += c.counters[i*16].Load()
    }
    return sum
}

// CPU pinning for better cache locality
func procPin() int {
    return runtime_procPin()
}

func procUnpin() {
    runtime_procUnpin()
}
```

### Pipeline Processing

```go
type Pipeline struct {
    stages []Stage
    buffer int
}

type Stage interface {
    Process(in <-chan Message) <-chan Message
}

// Ingestion stage
type IngestionStage struct {
    parser     Parser
    bufferPool *BytesPool
}

func (s *IngestionStage) Process(in <-chan Message) <-chan Message {
    out := make(chan Message, 1000)
    
    // Multiple workers for CPU-bound parsing
    workers := runtime.NumCPU()
    var wg sync.WaitGroup
    
    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            
            for msg := range in {
                // Parse with zero-copy
                entry, err := s.parser.Parse(msg.Data)
                if err != nil {
                    continue
                }
                
                out <- Message{
                    Entry:     entry,
                    Timestamp: msg.Timestamp,
                }
            }
        }()
    }
    
    go func() {
        wg.Wait()
        close(out)
    }()
    
    return out
}

// Aggregation stage with batching
type AggregationStage struct {
    window    time.Duration
    batchSize int
}

func (s *AggregationStage) Process(in <-chan Message) <-chan Message {
    out := make(chan Message, 100)
    
    go func() {
        defer close(out)
        
        ticker := time.NewTicker(s.window)
        defer ticker.Stop()
        
        batch := make([]Message, 0, s.batchSize)
        
        for {
            select {
            case msg, ok := <-in:
                if !ok {
                    if len(batch) > 0 {
                        s.processBatch(batch, out)
                    }
                    return
                }
                
                batch = append(batch, msg)
                if len(batch) >= s.batchSize {
                    s.processBatch(batch, out)
                    batch = batch[:0]
                }
                
            case <-ticker.C:
                if len(batch) > 0 {
                    s.processBatch(batch, out)
                    batch = batch[:0]
                }
            }
        }
    }()
    
    return out
}
```

### Query Engine

```go
type QueryEngine struct {
    index    Index
    executor QueryExecutor
}

type Query struct {
    Filter      Filter
    Aggregation *Aggregation
    TimeRange   TimeRange
    Limit       int
}

// Optimized query execution
func (e *QueryEngine) Execute(q Query) (*Result, error) {
    // Query optimization
    optimized := e.optimizer.Optimize(q)
    
    // Parallel execution for time ranges
    if q.TimeRange.Duration() > time.Hour {
        return e.executeParallel(optimized)
    }
    
    return e.executeSerial(optimized)
}

func (e *QueryEngine) executeParallel(q Query) (*Result, error) {
    // Split time range
    ranges := splitTimeRange(q.TimeRange, runtime.NumCPU())
    
    results := make(chan *Result, len(ranges))
    errors := make(chan error, len(ranges))
    
    var wg sync.WaitGroup
    for _, r := range ranges {
        wg.Add(1)
        go func(tr TimeRange) {
            defer wg.Done()
            
            subQuery := q
            subQuery.TimeRange = tr
            
            result, err := e.executeSerial(subQuery)
            if err != nil {
                errors <- err
                return
            }
            
            results <- result
        }(r)
    }
    
    wg.Wait()
    close(results)
    close(errors)
    
    // Merge results
    return mergeResults(results), nil
}
```

## Benchmarks Requeridos

### 1. Parser Benchmarks

```go
func BenchmarkParsers(b *testing.B) {
    parsers := []struct {
        name   string
        parser Parser
    }{
        {"Regex", NewRegexParser()},
        {"FastParser", NewFastParser()},
        {"UnsafeParser", NewUnsafeParser()},
        {"SIMDParser", NewSIMDParser()},
    }
    
    testData := []struct {
        name string
        data []byte
    }{
        {"Apache", loadTestData("apache.log")},
        {"Nginx", loadTestData("nginx.log")},
        {"JSON", loadTestData("json.log")},
    }
    
    for _, p := range parsers {
        for _, d := range testData {
            b.Run(p.name+"/"+d.name, func(b *testing.B) {
                b.SetBytes(int64(len(d.data)))
                b.ReportAllocs()
                
                for i := 0; i < b.N; i++ {
                    _, _ = p.parser.Parse(d.data)
                }
            })
        }
    }
}
```

### 2. Index Performance

```go
func BenchmarkIndex(b *testing.B) {
    index := NewInvertedIndex()
    
    // Populate with test data
    entries := generateLogEntries(1_000_000)
    for _, e := range entries {
        index.Add(e)
    }
    
    queries := []Query{
        {Filter: NewTermFilter("error")},
        {Filter: NewRangeFilter("status", 400, 599)},
        {Filter: NewAndFilter(
            NewTermFilter("GET"),
            NewTermFilter("/api"),
        )},
    }
    
    b.Run("Search", func(b *testing.B) {
        for i := 0; i < b.N; i++ {
            q := queries[i%len(queries)]
            _ = index.Search(q)
        }
    })
    
    b.Run("ConcurrentSearch", func(b *testing.B) {
        b.RunParallel(func(pb *testing.PB) {
            i := 0
            for pb.Next() {
                q := queries[i%len(queries)]
                _ = index.Search(q)
                i++
            }
        })
    })
}
```

### 3. End-to-End Benchmark

```go
func BenchmarkE2E(b *testing.B) {
    system := NewLogAnalyzer()
    
    // Generate realistic workload
    logFiles := []string{
        "testdata/1gb.log",
        "testdata/5gb.log",
        "testdata/10gb.log",
    }
    
    for _, file := range logFiles {
        b.Run(filepath.Base(file), func(b *testing.B) {
            b.ReportAllocs()
            
            start := time.Now()
            stats, err := system.AnalyzeFile(file)
            if err != nil {
                b.Fatal(err)
            }
            
            duration := time.Since(start)
            fileSize := getFileSize(file)
            throughput := float64(fileSize) / duration.Seconds() / 1024 / 1024
            
            b.ReportMetric(throughput, "MB/s")
            b.ReportMetric(float64(stats.LinesProcessed)/duration.Seconds(), "lines/s")
            b.ReportMetric(float64(stats.MemoryUsed)/1024/1024, "MB")
        })
    }
}
```

## Profile Analysis Tasks

### 1. CPU Profiling
```bash
# Generate CPU profile
go test -bench=BenchmarkE2E -cpuprofile=cpu.prof

# Analyze
go tool pprof -http=:8080 cpu.prof
```

### 2. Memory Profiling
```bash
# Memory allocations
go test -bench=. -memprofile=mem.prof -memprofilerate=1

# Analyze allocations
go tool pprof -alloc_space mem.prof
```

### 3. Trace Analysis
```bash
# Generate trace
go test -trace=trace.out

# View trace
go tool trace trace.out
```

## Performance Goals

### Métricas Objetivo

1. **Parsing**: > 5M lines/second per core
2. **Indexing**: < 100ns per entry insertion
3. **Query**: < 1ms for simple queries on 1M entries
4. **Memory**: < 100 bytes per log entry overhead
5. **GC Pause**: < 1ms p99

### Optimization Checklist

- [ ] Zero-allocation parsing
- [ ] Memory pooling implemented
- [ ] Lock-free data structures where appropriate
- [ ] SIMD optimizations for search
- [ ] Proper CPU cache utilization
- [ ] Minimal GC pressure
- [ ] Efficient serialization
- [ ] Batching for I/O operations

## Testing Requirements

### Load Tests

```go
func TestHighLoad(t *testing.T) {
    system := NewLogAnalyzer()
    
    // Generate 10M log entries
    generator := NewLogGenerator()
    
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
    defer cancel()
    
    stats := system.ProcessStream(ctx, generator.Stream())
    
    require.Greater(t, stats.LinesProcessed, 10_000_000)
    require.Less(t, stats.MemoryUsed, 1<<30) // < 1GB
    require.Less(t, stats.P99Latency, 10*time.Millisecond)
}
```

### Profiling Comparison

```go
func TestOptimizationImpact(t *testing.T) {
    versions := []struct {
        name    string
        factory func() Analyzer
    }{
        {"Baseline", NewBaselineAnalyzer},
        {"Optimized", NewOptimizedAnalyzer},
    }
    
    for _, v := range versions {
        t.Run(v.name, func(t *testing.T) {
            analyzer := v.factory()
            
            start := time.Now()
            initialMem := runtime.MemStats{}
            runtime.ReadMemStats(&initialMem)
            
            // Process test workload
            stats := analyzer.Process(testWorkload)
            
            finalMem := runtime.MemStats{}
            runtime.ReadMemStats(&finalMem)
            duration := time.Since(start)
            
            t.Logf("Duration: %v", duration)
            t.Logf("Memory: %d MB", (finalMem.TotalAlloc-initialMem.TotalAlloc)/1024/1024)
            t.Logf("GC runs: %d", finalMem.NumGC-initialMem.NumGC)
            t.Logf("Throughput: %.2f MB/s", float64(testWorkloadSize)/duration.Seconds()/1024/1024)
        })
    }
}
```

## Puntos Extra

1. **Custom Allocator**: Implementar slab allocator para log entries
2. **SIMD Search**: Usar ensamblador para búsqueda de patrones
3. **Memory Mapping**: Usar mmap para archivos grandes
4. **Compression**: Implementar compresión on-the-fly
5. **GPU Processing**: Offload pattern matching a GPU
6. **Distributed Mode**: Sharding across multiple nodes
7. **Real-time Streaming**: Tail -f con análisis en tiempo real
8. **Machine Learning**: Detección de anomalías con ML