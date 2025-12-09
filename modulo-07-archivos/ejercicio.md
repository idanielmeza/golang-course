# Ejercicio: Sistema de Gestión de Documentos

## Objetivo
Crear un sistema completo de gestión de documentos que permita cargar, procesar, almacenar y compartir archivos de manera segura y eficiente.

## Requisitos Funcionales

### 1. Gestión de Archivos
- **Upload**: Simple y resumible para archivos grandes
- **Download**: Con soporte para range requests
- **Eliminación**: Con soft delete y papelera
- **Versionado**: Mantener historial de versiones
- **Metadatos**: Tags, descripción, categorías

### 2. Procesamiento
- **Imágenes**: Redimensionar, generar thumbnails, conversión de formato
- **Documentos**: Extraer texto, generar preview
- **Videos**: Generar thumbnails, extraer metadata
- **Compresión**: ZIP/TAR de múltiples archivos
- **Antivirus**: Escaneo antes de almacenar

### 3. Almacenamiento
- **Multi-storage**: Local, S3, Google Cloud Storage
- **Redundancia**: Replicación entre storages
- **Cuotas**: Límites por usuario/organización
- **Limpieza**: Eliminar archivos antiguos/no usados

### 4. Compartir
- **Links públicos**: Con expiración opcional
- **Permisos**: Lectura, escritura, eliminación
- **Colaboración**: Compartir con usuarios específicos
- **Auditoría**: Log de accesos y cambios

## Requisitos Técnicos

### 1. API REST
- Upload endpoint con multipart y resumible
- Download con streaming y byte ranges
- Búsqueda y filtrado de archivos
- Bulk operations

### 2. Procesamiento Asíncrono
- Cola de trabajos para procesamiento
- Workers concurrentes con rate limiting
- Retry con backoff exponencial
- Progress tracking

### 3. Seguridad
- Validación estricta de archivos
- Sanitización de nombres
- Escaneo de virus
- Encriptación en reposo

### 4. Performance
- Caching de metadatos
- CDN para archivos estáticos
- Compresión on-the-fly
- Lazy loading de directorios grandes

## Estructura del Proyecto

```
ejercicio/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   │   ├── upload.go
│   │   │   ├── download.go
│   │   │   ├── file.go
│   │   │   └── share.go
│   │   └── middleware/
│   │       ├── auth.go
│   │       ├── ratelimit.go
│   │       └── cors.go
│   ├── domain/
│   │   ├── file.go
│   │   ├── user.go
│   │   ├── share.go
│   │   └── version.go
│   ├── service/
│   │   ├── file.go
│   │   ├── processor.go
│   │   ├── storage.go
│   │   └── antivirus.go
│   ├── storage/
│   │   ├── interface.go
│   │   ├── local.go
│   │   ├── s3.go
│   │   └── multi.go
│   ├── processor/
│   │   ├── image.go
│   │   ├── document.go
│   │   ├── video.go
│   │   └── archive.go
│   ├── repository/
│   │   └── postgres/
│   │       ├── file.go
│   │       └── share.go
│   └── worker/
│       ├── queue.go
│       ├── processor.go
│       └── jobs.go
├── pkg/
│   ├── resumable/
│   │   └── upload.go
│   ├── security/
│   │   ├── scanner.go
│   │   └── validator.go
│   └── utils/
│       └── file.go
├── migrations/
├── configs/
├── docker-compose.yml
├── Makefile
└── README.md
```

## Modelos de Dominio

```go
// File representa un archivo en el sistema
type File struct {
    ID           string
    UserID       string
    Name         string
    OriginalName string
    Size         int64
    MimeType     string
    Extension    string
    Path         string
    StorageType  string
    Checksum     string
    
    // Metadatos
    Tags         []string
    Description  string
    Category     string
    
    // Versioning
    Version      int
    ParentID     string
    
    // Estado
    Status       FileStatus
    ProcessedAt  *time.Time
    
    // Seguridad
    Encrypted    bool
    VirusScan    *VirusScanResult
    
    // Auditoría
    CreatedAt    time.Time
    UpdatedAt    time.Time
    DeletedAt    *time.Time
}

// Share representa un archivo compartido
type Share struct {
    ID          string
    FileID      string
    UserID      string
    Token       string
    
    // Permisos
    CanView     bool
    CanDownload bool
    CanEdit     bool
    CanDelete   bool
    
    // Restricciones
    ExpiresAt   *time.Time
    MaxDownloads *int
    Downloads    int
    Password     string
    
    // Auditoría
    CreatedAt   time.Time
    LastAccess  *time.Time
}

// ProcessingJob representa un trabajo de procesamiento
type ProcessingJob struct {
    ID          string
    FileID      string
    Type        JobType
    Priority    int
    Status      JobStatus
    
    // Configuración
    Options     map[string]interface{}
    
    // Progreso
    Progress    int
    TotalSteps  int
    CurrentStep string
    
    // Resultado
    Result      interface{}
    Error       string
    
    // Timing
    CreatedAt   time.Time
    StartedAt   *time.Time
    CompletedAt *time.Time
    
    // Retry
    Attempts    int
    MaxAttempts int
    NextRetry   *time.Time
}
```

## API Endpoints

### Upload
```
POST /api/v1/upload
POST /api/v1/upload/resumable/init
PUT  /api/v1/upload/resumable/{sessionId}/chunk/{chunkNumber}
POST /api/v1/upload/resumable/{sessionId}/complete
```

### Files
```
GET    /api/v1/files
GET    /api/v1/files/{id}
GET    /api/v1/files/{id}/download
GET    /api/v1/files/{id}/metadata
PUT    /api/v1/files/{id}
DELETE /api/v1/files/{id}
GET    /api/v1/files/{id}/versions
POST   /api/v1/files/{id}/restore/{version}
```

### Sharing
```
POST   /api/v1/files/{id}/share
GET    /api/v1/shares
GET    /api/v1/shares/{token}
DELETE /api/v1/shares/{id}
GET    /api/v1/public/{token}
```

### Bulk Operations
```
POST   /api/v1/files/bulk/download
POST   /api/v1/files/bulk/delete
POST   /api/v1/files/bulk/move
POST   /api/v1/files/bulk/tag
```

## Configuración de Procesadores

```go
// Image processor config
type ImageConfig struct {
    Thumbnail struct {
        Width  int
        Height int
        Format string
    }
    
    Resize struct {
        MaxWidth  int
        MaxHeight int
        Quality   int
    }
    
    Formats []string
}

// Document processor config  
type DocumentConfig struct {
    ExtractText bool
    GeneratePDF bool
    MaxPages    int
}

// Video processor config
type VideoConfig struct {
    ThumbnailAt   time.Duration
    ThumbnailSize string
    ExtractAudio  bool
}
```

## Ejemplo de Uso

```go
// Cliente de ejemplo
client := NewDocumentClient("http://localhost:8080", apiKey)

// Upload simple
file, _ := os.Open("document.pdf")
defer file.Close()

uploadResp, err := client.Upload(ctx, &UploadRequest{
    File:        file,
    Name:        "document.pdf",
    Tags:        []string{"important", "contracts"},
    Category:    "legal",
    Description: "Contract for project X",
})

// Upload resumible para archivos grandes
session, _ := client.InitResumableUpload(ctx, &ResumableRequest{
    FileName:  "large-video.mp4",
    FileSize:  1073741824, // 1GB
    ChunkSize: 5242880,    // 5MB chunks
})

// Upload por chunks
for i, chunk := range chunks {
    err := client.UploadChunk(ctx, session.ID, i, chunk)
    if err != nil {
        // Retry logic
    }
}

// Completar upload
file, _ := client.CompleteUpload(ctx, session.ID)

// Compartir archivo
share, _ := client.ShareFile(ctx, file.ID, &ShareRequest{
    ExpiresIn:   24 * time.Hour,
    MaxDownloads: 10,
    Password:    "secret123",
    Permissions: []string{"view", "download"},
})

fmt.Printf("Share link: %s\n", share.PublicURL)

// Buscar archivos
files, _ := client.SearchFiles(ctx, &SearchRequest{
    Query:    "contract",
    Tags:     []string{"legal"},
    FromDate: time.Now().AddDate(0, -1, 0),
    SortBy:   "created_at",
    Order:    "desc",
})

// Download con progress
reader, _ := client.Download(ctx, file.ID)
defer reader.Close()

progressReader := &ProgressReader{
    Reader: reader,
    Total:  file.Size,
    OnProgress: func(n int64) {
        percent := float64(n) / float64(file.Size) * 100
        fmt.Printf("Downloaded: %.2f%%\n", percent)
    },
}

out, _ := os.Create("downloaded.pdf")
io.Copy(out, progressReader)
```

## Puntos Extra

1. **Implementar OCR** para documentos escaneados
2. **Preview en tiempo real** de documentos Office
3. **Deduplicación** basada en hash de contenido
4. **Backup automático** a almacenamiento externo
5. **API GraphQL** además de REST
6. **WebDAV server** para acceso desde aplicaciones
7. **Integración con editores** (OnlyOffice, Collabora)
8. **Machine Learning** para categorización automática