# Módulo 7: Carga de Archivos y Procesamiento

## Introducción

El manejo de archivos es una tarea común en aplicaciones backend. Este módulo cubre desde la carga básica de archivos hasta procesamiento avanzado, streaming y almacenamiento en la nube.

## Carga de Archivos HTTP

### Multipart Form Data

```go
// Handler básico para carga de archivos
func uploadHandler(w http.ResponseWriter, r *http.Request) {
    // Limitar tamaño del archivo (10 MB)
    r.ParseMultipartForm(10 << 20)
    
    // Obtener archivo del form
    file, handler, err := r.FormFile("uploadFile")
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    defer file.Close()
    
    // Información del archivo
    fmt.Printf("Uploaded File: %+v\n", handler.Filename)
    fmt.Printf("File Size: %+v\n", handler.Size)
    fmt.Printf("MIME Header: %+v\n", handler.Header)
    
    // Crear archivo temporal
    tempFile, err := os.CreateTemp("temp-images", "upload-*.png")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer tempFile.Close()
    
    // Copiar contenido
    fileBytes, err := io.ReadAll(file)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    tempFile.Write(fileBytes)
    
    fmt.Fprintf(w, "Successfully Uploaded File\n")
}
```

### Validación de Archivos

```go
type FileValidator struct {
    MaxSize      int64
    AllowedTypes []string
    AllowedExts  []string
}

func (v *FileValidator) Validate(handler *multipart.FileHeader) error {
    // Validar tamaño
    if handler.Size > v.MaxSize {
        return fmt.Errorf("file size %d exceeds maximum allowed %d", 
            handler.Size, v.MaxSize)
    }
    
    // Validar extensión
    ext := strings.ToLower(filepath.Ext(handler.Filename))
    validExt := false
    for _, allowedExt := range v.AllowedExts {
        if ext == allowedExt {
            validExt = true
            break
        }
    }
    if !validExt {
        return fmt.Errorf("file extension %s not allowed", ext)
    }
    
    // Validar MIME type
    file, err := handler.Open()
    if err != nil {
        return err
    }
    defer file.Close()
    
    // Leer primeros 512 bytes para detectar content type
    buffer := make([]byte, 512)
    _, err = file.Read(buffer)
    if err != nil {
        return err
    }
    
    contentType := http.DetectContentType(buffer)
    validType := false
    for _, allowedType := range v.AllowedTypes {
        if strings.HasPrefix(contentType, allowedType) {
            validType = true
            break
        }
    }
    
    if !validType {
        return fmt.Errorf("file type %s not allowed", contentType)
    }
    
    return nil
}
```

## Streaming de Archivos

### Upload con Streaming

```go
func streamUploadHandler(w http.ResponseWriter, r *http.Request) {
    // Parse del multipart reader
    reader, err := r.MultipartReader()
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    // Procesar cada parte
    for {
        part, err := reader.NextPart()
        if err == io.EOF {
            break
        }
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        
        // Solo procesar archivos
        if part.FileName() == "" {
            continue
        }
        
        // Crear archivo destino
        dst, err := os.Create(fmt.Sprintf("uploads/%s", part.FileName()))
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        
        // Copiar con buffer limitado para evitar uso excesivo de memoria
        buffer := make([]byte, 32*1024) // 32KB buffer
        _, err = io.CopyBuffer(dst, part, buffer)
        dst.Close()
        
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
    }
    
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, "Upload completed")
}
```

### Download con Streaming

```go
func streamDownloadHandler(w http.ResponseWriter, r *http.Request) {
    filePath := r.URL.Query().Get("file")
    
    // Validar path (evitar directory traversal)
    if strings.Contains(filePath, "..") {
        http.Error(w, "Invalid file path", http.StatusBadRequest)
        return
    }
    
    // Abrir archivo
    file, err := os.Open(filepath.Join("uploads", filePath))
    if err != nil {
        http.Error(w, "File not found", http.StatusNotFound)
        return
    }
    defer file.Close()
    
    // Obtener información del archivo
    stat, err := file.Stat()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    // Headers para descarga
    w.Header().Set("Content-Disposition", 
        fmt.Sprintf("attachment; filename=\"%s\"", stat.Name()))
    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("Content-Length", fmt.Sprintf("%d", stat.Size()))
    
    // Streaming del archivo
    io.Copy(w, file)
}
```

## Procesamiento de Archivos

### Procesamiento de Imágenes

```go
import (
    "image"
    "image/jpeg"
    "image/png"
    "github.com/disintegration/imaging"
)

type ImageProcessor struct {
    MaxWidth  int
    MaxHeight int
    Quality   int
}

func (p *ImageProcessor) ProcessImage(input io.Reader, output io.Writer, 
    format string) error {
    // Decodificar imagen
    img, _, err := image.Decode(input)
    if err != nil {
        return fmt.Errorf("failed to decode image: %w", err)
    }
    
    // Redimensionar si es necesario
    bounds := img.Bounds()
    width := bounds.Dx()
    height := bounds.Dy()
    
    if width > p.MaxWidth || height > p.MaxHeight {
        img = imaging.Fit(img, p.MaxWidth, p.MaxHeight, imaging.Lanczos)
    }
    
    // Aplicar filtros adicionales
    img = imaging.Sharpen(img, 0.5)
    
    // Codificar imagen
    switch format {
    case "jpeg", "jpg":
        opts := &jpeg.Options{Quality: p.Quality}
        return jpeg.Encode(output, img, opts)
    case "png":
        return png.Encode(output, img)
    default:
        return fmt.Errorf("unsupported format: %s", format)
    }
}

// Generar thumbnails
func (p *ImageProcessor) GenerateThumbnail(input io.Reader, output io.Writer,
    width, height int) error {
    img, _, err := image.Decode(input)
    if err != nil {
        return err
    }
    
    // Crear thumbnail
    thumb := imaging.Thumbnail(img, width, height, imaging.Lanczos)
    
    // Guardar como JPEG con calidad reducida
    return jpeg.Encode(output, thumb, &jpeg.Options{Quality: 75})
}
```

### Procesamiento de CSV

```go
import (
    "encoding/csv"
    "io"
)

type CSVProcessor struct {
    BatchSize int
}

func (p *CSVProcessor) ProcessCSV(input io.Reader, 
    processor func([][]string) error) error {
    reader := csv.NewReader(input)
    
    // Configuración del reader
    reader.Comma = ','
    reader.LazyQuotes = true
    
    batch := make([][]string, 0, p.BatchSize)
    
    for {
        record, err := reader.Read()
        if err == io.EOF {
            // Procesar último batch
            if len(batch) > 0 {
                if err := processor(batch); err != nil {
                    return err
                }
            }
            break
        }
        if err != nil {
            return fmt.Errorf("error reading CSV: %w", err)
        }
        
        batch = append(batch, record)
        
        // Procesar batch cuando está lleno
        if len(batch) >= p.BatchSize {
            if err := processor(batch); err != nil {
                return err
            }
            batch = batch[:0] // Reset batch
        }
    }
    
    return nil
}
```

## Almacenamiento en la Nube

### Interface de Storage

```go
type Storage interface {
    Upload(ctx context.Context, key string, reader io.Reader, 
        metadata map[string]string) error
    Download(ctx context.Context, key string, writer io.Writer) error
    Delete(ctx context.Context, key string) error
    GetURL(ctx context.Context, key string, expiry time.Duration) (string, error)
    List(ctx context.Context, prefix string) ([]StorageItem, error)
}

type StorageItem struct {
    Key          string
    Size         int64
    LastModified time.Time
    ETag         string
}
```

### Implementación Local

```go
type LocalStorage struct {
    basePath string
}

func NewLocalStorage(basePath string) *LocalStorage {
    return &LocalStorage{basePath: basePath}
}

func (s *LocalStorage) Upload(ctx context.Context, key string, 
    reader io.Reader, metadata map[string]string) error {
    
    filePath := filepath.Join(s.basePath, key)
    
    // Crear directorio si no existe
    dir := filepath.Dir(filePath)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("failed to create directory: %w", err)
    }
    
    // Crear archivo
    file, err := os.Create(filePath)
    if err != nil {
        return fmt.Errorf("failed to create file: %w", err)
    }
    defer file.Close()
    
    // Copiar contenido
    _, err = io.Copy(file, reader)
    if err != nil {
        return fmt.Errorf("failed to write file: %w", err)
    }
    
    // Guardar metadata
    if len(metadata) > 0 {
        metaPath := filePath + ".meta"
        metaData, _ := json.Marshal(metadata)
        os.WriteFile(metaPath, metaData, 0644)
    }
    
    return nil
}
```

### Upload Resumible

```go
type ResumableUpload struct {
    storage     Storage
    chunkSize   int64
    tempDir     string
}

type UploadSession struct {
    ID           string
    FileName     string
    TotalSize    int64
    UploadedSize int64
    ChunkSize    int64
    Chunks       map[int]bool
}

func (r *ResumableUpload) InitiateUpload(fileName string, 
    totalSize int64) (*UploadSession, error) {
    
    session := &UploadSession{
        ID:        uuid.New().String(),
        FileName:  fileName,
        TotalSize: totalSize,
        ChunkSize: r.chunkSize,
        Chunks:    make(map[int]bool),
    }
    
    // Guardar sesión
    sessionPath := filepath.Join(r.tempDir, session.ID + ".session")
    data, _ := json.Marshal(session)
    if err := os.WriteFile(sessionPath, data, 0644); err != nil {
        return nil, err
    }
    
    return session, nil
}

func (r *ResumableUpload) UploadChunk(sessionID string, chunkNumber int,
    reader io.Reader) error {
    
    // Cargar sesión
    session, err := r.loadSession(sessionID)
    if err != nil {
        return err
    }
    
    // Guardar chunk
    chunkPath := filepath.Join(r.tempDir, 
        fmt.Sprintf("%s.chunk.%d", sessionID, chunkNumber))
    
    file, err := os.Create(chunkPath)
    if err != nil {
        return err
    }
    defer file.Close()
    
    written, err := io.Copy(file, reader)
    if err != nil {
        return err
    }
    
    // Actualizar sesión
    session.Chunks[chunkNumber] = true
    session.UploadedSize += written
    
    // Si todos los chunks están completos, ensamblar archivo
    if r.isComplete(session) {
        return r.assembleFile(session)
    }
    
    return r.saveSession(session)
}
```

## Procesamiento Asíncrono

### Job Queue para Procesamiento

```go
type FileJob struct {
    ID       string
    Type     string
    FilePath string
    Options  map[string]interface{}
    Status   JobStatus
    Result   interface{}
    Error    error
}

type JobStatus string

const (
    JobStatusPending    JobStatus = "pending"
    JobStatusProcessing JobStatus = "processing"
    JobStatusCompleted  JobStatus = "completed"
    JobStatusFailed     JobStatus = "failed"
)

type FileProcessor struct {
    jobs      chan *FileJob
    workers   int
    storage   Storage
    processors map[string]ProcessorFunc
}

type ProcessorFunc func(ctx context.Context, job *FileJob) error

func (p *FileProcessor) Start(ctx context.Context) {
    for i := 0; i < p.workers; i++ {
        go p.worker(ctx, i)
    }
}

func (p *FileProcessor) worker(ctx context.Context, id int) {
    for {
        select {
        case <-ctx.Done():
            return
        case job := <-p.jobs:
            p.processJob(ctx, job)
        }
    }
}

func (p *FileProcessor) processJob(ctx context.Context, job *FileJob) {
    job.Status = JobStatusProcessing
    
    processor, exists := p.processors[job.Type]
    if !exists {
        job.Status = JobStatusFailed
        job.Error = fmt.Errorf("unknown job type: %s", job.Type)
        return
    }
    
    if err := processor(ctx, job); err != nil {
        job.Status = JobStatusFailed
        job.Error = err
        return
    }
    
    job.Status = JobStatusCompleted
}
```

## Seguridad en Manejo de Archivos

### Sanitización de Nombres

```go
func SanitizeFileName(filename string) string {
    // Remover path traversal
    filename = filepath.Base(filename)
    
    // Reemplazar caracteres peligrosos
    replacer := strings.NewReplacer(
        "..", "_",
        "/", "_",
        "\\", "_",
        " ", "_",
    )
    
    filename = replacer.Replace(filename)
    
    // Limitar longitud
    if len(filename) > 255 {
        ext := filepath.Ext(filename)
        name := filename[:255-len(ext)]
        filename = name + ext
    }
    
    return filename
}

// Generar nombre único
func GenerateUniqueFileName(originalName string) string {
    ext := filepath.Ext(originalName)
    name := strings.TrimSuffix(originalName, ext)
    
    // Agregar timestamp y UUID
    uniqueName := fmt.Sprintf("%s_%d_%s%s",
        name,
        time.Now().Unix(),
        uuid.New().String()[:8],
        ext,
    )
    
    return SanitizeFileName(uniqueName)
}
```

### Antivirus Scanning

```go
type AntivirusScanner interface {
    Scan(filePath string) (bool, error)
}

type ClamAVScanner struct {
    socketPath string
}

func (s *ClamAVScanner) Scan(filePath string) (bool, error) {
    // Conectar a ClamAV daemon
    conn, err := net.Dial("unix", s.socketPath)
    if err != nil {
        return false, err
    }
    defer conn.Close()
    
    // Enviar comando SCAN
    _, err = fmt.Fprintf(conn, "SCAN %s\n", filePath)
    if err != nil {
        return false, err
    }
    
    // Leer respuesta
    scanner := bufio.NewScanner(conn)
    if scanner.Scan() {
        response := scanner.Text()
        // ClamAV retorna "OK" si el archivo está limpio
        return strings.Contains(response, "OK"), nil
    }
    
    return false, fmt.Errorf("no response from antivirus")
}
```

## Optimización de Performance

### Concurrent Upload

```go
func ConcurrentUpload(files []string, storage Storage, workers int) error {
    var wg sync.WaitGroup
    errors := make(chan error, len(files))
    semaphore := make(chan struct{}, workers)
    
    for _, filePath := range files {
        wg.Add(1)
        go func(path string) {
            defer wg.Done()
            
            // Adquirir semáforo
            semaphore <- struct{}{}
            defer func() { <-semaphore }()
            
            // Abrir archivo
            file, err := os.Open(path)
            if err != nil {
                errors <- fmt.Errorf("failed to open %s: %w", path, err)
                return
            }
            defer file.Close()
            
            // Upload
            key := filepath.Base(path)
            if err := storage.Upload(context.Background(), key, file, nil); err != nil {
                errors <- fmt.Errorf("failed to upload %s: %w", path, err)
                return
            }
        }(filePath)
    }
    
    // Esperar a que terminen todos
    wg.Wait()
    close(errors)
    
    // Recolectar errores
    var errs []error
    for err := range errors {
        errs = append(errs, err)
    }
    
    if len(errs) > 0 {
        return fmt.Errorf("upload errors: %v", errs)
    }
    
    return nil
}
```

### Memory-Mapped Files

```go
import "golang.org/x/exp/mmap"

func ProcessLargeFile(filePath string) error {
    // Abrir archivo con mmap
    reader, err := mmap.Open(filePath)
    if err != nil {
        return err
    }
    defer reader.Close()
    
    // Procesar en chunks sin cargar todo en memoria
    chunkSize := 1024 * 1024 // 1MB chunks
    for i := 0; i < reader.Len(); i += chunkSize {
        end := i + chunkSize
        if end > reader.Len() {
            end = reader.Len()
        }
        
        // Procesar chunk
        chunk := make([]byte, end-i)
        _, err := reader.ReadAt(chunk, int64(i))
        if err != nil {
            return err
        }
        
        // Procesar datos...
    }
    
    return nil
}
```