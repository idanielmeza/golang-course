# Ejercicio: Sistema de Procesamiento de Imágenes Concurrente

## Objetivo
Crear un sistema que procese imágenes de manera concurrente, aplicando diferentes filtros y transformaciones, demostrando el uso avanzado de goroutines, channels, y patrones de concurrencia.

## Requisitos Funcionales

### Sistema de Procesamiento
1. **Pipeline de procesamiento**: Múltiples etapas de transformación
2. **Worker pool**: Para procesar imágenes en paralelo
3. **Rate limiting**: Controlar la cantidad de procesamiento simultáneo
4. **Progress tracking**: Reportar progreso en tiempo real
5. **Cancelación**: Poder cancelar trabajos en progreso
6. **Retry mechanism**: Reintentar operaciones fallidas

### Operaciones de Imagen (Simuladas)
- Resize: Cambiar tamaño
- Filter: Aplicar filtros (blur, sharpen, grayscale)
- Watermark: Agregar marca de agua
- Compress: Comprimir imagen
- Upload: Subir a storage (simulado)

## Requisitos Técnicos

### 1. Arquitectura Concurrente
- Pipeline pattern para las etapas de procesamiento
- Worker pool con límite configurable
- Fan-out/fan-in para distribución de trabajo
- Graceful shutdown con context

### 2. Comunicación
- Channels tipados para cada etapa
- Buffered channels donde sea apropiado
- Select statements para timeouts
- Broadcast de eventos de progreso

### 3. Sincronización
- sync.WaitGroup para coordinar workers
- sync.Once para inicialización
- atomic counters para estadísticas
- Mutexes solo donde sea absolutamente necesario

### 4. Manejo de Errores
- Propagación de errores a través del pipeline
- Circuit breaker para operaciones que fallan repetidamente
- Retry con backoff exponencial
- Timeout handling

## Estructura del Proyecto

```
ejercicio/
├── cmd/
│   └── processor/
│       └── main.go
├── internal/
│   ├── processor/
│   │   ├── pipeline.go
│   │   ├── worker.go
│   │   └── manager.go
│   ├── operations/
│   │   ├── resize.go
│   │   ├── filter.go
│   │   ├── watermark.go
│   │   ├── compress.go
│   │   └── upload.go
│   ├── models/
│   │   └── image.go
│   └── monitor/
│       └── progress.go
├── pkg/
│   ├── ratelimit/
│   │   └── limiter.go
│   └── retry/
│       └── retry.go
├── go.mod
└── README.md
```

## Componentes a Implementar

### 1. Image Model
```go
type Image struct {
    ID       string
    Path     string
    Size     int64
    Format   string
    Status   Status
    Results  map[string]interface{}
    Error    error
}

type Status string

const (
    StatusPending    Status = "pending"
    StatusProcessing Status = "processing"
    StatusCompleted  Status = "completed"
    StatusFailed     Status = "failed"
    StatusCancelled  Status = "cancelled"
)
```

### 2. Pipeline Stages
```go
type Stage interface {
    Process(context.Context, *Image) error
    Name() string
}

type Pipeline struct {
    stages []Stage
    // Configuración de concurrencia
}
```

### 3. Worker Pool
```go
type WorkerPool struct {
    workers   int
    jobQueue  chan Job
    results   chan Result
    wg        sync.WaitGroup
    ctx       context.Context
    cancel    context.CancelFunc
}
```

### 4. Progress Monitor
```go
type ProgressMonitor struct {
    totalJobs     atomic.Int64
    completedJobs atomic.Int64
    failedJobs    atomic.Int64
    subscribers   []chan<- Progress
    mu            sync.RWMutex
}

type Progress struct {
    Total     int64
    Completed int64
    Failed    int64
    Current   string
    Timestamp time.Time
}
```

### 5. Rate Limiter
```go
type RateLimiter struct {
    rate     int
    burst    int
    tokens   chan struct{}
    ticker   *time.Ticker
}
```

## Casos de Uso a Implementar

### 1. Procesamiento Batch
- Procesar múltiples imágenes con diferentes configuraciones
- Aplicar pipeline de transformaciones
- Generar reporte de resultados

### 2. Procesamiento con Prioridad
- Imágenes urgentes se procesan primero
- Sistema de colas con prioridad
- Preemption de trabajos de baja prioridad

### 3. Procesamiento Distribuido
- Simular múltiples nodos de procesamiento
- Balanceo de carga entre workers
- Tolerancia a fallos de nodos

### 4. Streaming Pipeline
- Procesar imágenes conforme llegan
- No esperar a tener todo el batch
- Backpressure handling

## Métricas y Monitoreo

Implementar collectors para:
- Throughput (imágenes/segundo)
- Latencia por operación
- Uso de recursos (goroutines activas)
- Tasa de error
- Queue depth

## Ejemplo de Uso

```go
func main() {
    // Crear pipeline
    pipeline := NewPipeline(
        &ResizeStage{Width: 800, Height: 600},
        &FilterStage{Type: "blur"},
        &WatermarkStage{Text: "SAMPLE"},
        &CompressStage{Quality: 85},
        &UploadStage{Bucket: "processed"},
    )
    
    // Configurar processor
    processor := NewProcessor(
        WithWorkers(10),
        WithRateLimit(100, 10), // 100 req/s, burst 10
        WithTimeout(30*time.Second),
        WithRetry(3, time.Second),
    )
    
    // Monitor de progreso
    progress := processor.Subscribe()
    go func() {
        for p := range progress {
            fmt.Printf("Progress: %d/%d (failed: %d)\n", 
                p.Completed, p.Total, p.Failed)
        }
    }()
    
    // Procesar imágenes
    images := loadImages("./input")
    results, err := processor.ProcessBatch(ctx, images, pipeline)
    if err != nil {
        log.Fatal(err)
    }
    
    // Generar reporte
    generateReport(results)
}
```

## Puntos Extra

1. **Implementar Circuit Breaker**: Para operaciones que fallan frecuentemente
2. **Hot Reload**: Cambiar configuración sin detener el procesamiento
3. **Distributed Tracing**: Seguir el procesamiento a través del pipeline
4. **Graceful Degradation**: Continuar con operaciones reducidas si falla algún componente
5. **Benchmarks**: Comparar diferentes estrategias de concurrencia