# Ejercicio: Sistema de Procesamiento de Imágenes Serverless

## Objetivo
Crear un sistema completo de procesamiento de imágenes utilizando servicios AWS, implementando una arquitectura serverless escalable y resiliente.

## Arquitectura del Sistema

El sistema procesará imágenes subidas por usuarios, generando diferentes versiones (thumbnails, optimizadas, etc.) y almacenándolas para servir a través de CloudFront.

### Componentes:
1. **S3**: Almacenamiento de imágenes originales y procesadas
2. **Lambda**: Procesamiento de imágenes
3. **SQS**: Cola de trabajos de procesamiento
4. **DynamoDB**: Metadata de imágenes
5. **SNS**: Notificaciones de procesamiento
6. **API Gateway**: API REST para el sistema
7. **CloudFront**: CDN para servir imágenes
8. **Secrets Manager**: Gestión de API keys

## Requisitos Funcionales

### 1. Upload de Imágenes
- Upload directo a S3 con presigned URLs
- Validación de formato y tamaño
- Generación automática de trabajos de procesamiento
- Metadata tracking en DynamoDB

### 2. Procesamiento de Imágenes
- Generación de thumbnails (150x150, 300x300)
- Optimización para web (compresión)
- Conversión de formatos (WebP, AVIF)
- Detección de contenido inapropiado
- Extracción de metadata EXIF

### 3. Gestión y Consulta
- API para listar imágenes por usuario
- Búsqueda por tags y metadata
- Estadísticas de uso
- Gestión de cuotas por usuario

### 4. Distribución
- URLs de CDN para cada versión
- Invalidación de cache automática
- Protección con signed URLs para contenido privado

## Requisitos Técnicos

### 1. Serverless
- Lambda functions para cada operación
- API Gateway para endpoints REST
- Step Functions para workflows complejos

### 2. Seguridad
- IAM roles con least privilege
- Encriptación en reposo y tránsito
- Validación de contenido
- Rate limiting por usuario

### 3. Escalabilidad
- Auto-scaling de Lambda
- DynamoDB on-demand
- S3 lifecycle policies
- SQS con dead letter queues

### 4. Monitoreo
- CloudWatch logs y métricas
- X-Ray tracing
- Alertas por errores
- Dashboard de métricas

## Estructura del Proyecto

```
ejercicio/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── cli/
│       └── main.go
├── internal/
│   ├── handlers/
│   │   ├── upload.go
│   │   ├── process.go
│   │   ├── query.go
│   │   └── admin.go
│   ├── processors/
│   │   ├── thumbnail.go
│   │   ├── optimize.go
│   │   ├── convert.go
│   │   └── analyze.go
│   ├── models/
│   │   ├── image.go
│   │   ├── job.go
│   │   └── user.go
│   └── services/
│       ├── storage.go
│       ├── database.go
│       ├── queue.go
│       └── notification.go
├── lambda/
│   ├── upload-handler/
│   ├── process-image/
│   ├── cleanup/
│   └── analytics/
├── infrastructure/
│   ├── cloudformation/
│   └── terraform/
├── pkg/
│   ├── aws/
│   ├── image/
│   └── validation/
├── scripts/
├── Makefile
└── serverless.yml
```

## Modelos de Datos

### DynamoDB Schema

```go
// Tabla: images
type Image struct {
    // Partition key: user_id
    // Sort key: image_id
    UserID      string    `dynamodbav:"user_id"`
    ImageID     string    `dynamodbav:"image_id"`
    
    // Atributos
    OriginalKey string    `dynamodbav:"original_key"`
    FileName    string    `dynamodbav:"file_name"`
    FileSize    int64     `dynamodbav:"file_size"`
    MimeType    string    `dynamodbav:"mime_type"`
    
    // Metadata
    Width       int       `dynamodbav:"width"`
    Height      int       `dynamodbav:"height"`
    Tags        []string  `dynamodbav:"tags"`
    EXIF        map[string]interface{} `dynamodbav:"exif,omitempty"`
    
    // Versiones procesadas
    Versions    map[string]Version `dynamodbav:"versions"`
    
    // Estado
    Status      string    `dynamodbav:"status"` // pending, processing, completed, failed
    ProcessedAt *time.Time `dynamodbav:"processed_at,omitempty"`
    Error       string    `dynamodbav:"error,omitempty"`
    
    // Auditoría
    CreatedAt   time.Time `dynamodbav:"created_at"`
    UpdatedAt   time.Time `dynamodbav:"updated_at"`
    
    // GSI: status-created_at-index
    StatusGSI   string    `dynamodbav:"status_gsi"`
}

type Version struct {
    Key         string    `dynamodbav:"key"`
    Width       int       `dynamodbav:"width"`
    Height      int       `dynamodbav:"height"`
    FileSize    int64     `dynamodbav:"file_size"`
    Format      string    `dynamodbav:"format"`
    CDNUrl      string    `dynamodbav:"cdn_url"`
}

// Tabla: users
type User struct {
    // Partition key: user_id
    UserID      string    `dynamodbav:"user_id"`
    
    // Quotas
    StorageUsed int64     `dynamodbav:"storage_used"`
    StorageLimit int64    `dynamodbav:"storage_limit"`
    ImagesCount int       `dynamodbav:"images_count"`
    ImagesLimit int       `dynamodbav:"images_limit"`
    
    // Settings
    DefaultPrivacy string `dynamodbav:"default_privacy"`
    WebhookURL    string  `dynamodbav:"webhook_url,omitempty"`
    
    CreatedAt   time.Time `dynamodbav:"created_at"`
    UpdatedAt   time.Time `dynamodbav:"updated_at"`
}
```

### SQS Message Format

```go
type ProcessingJob struct {
    JobID       string                 `json:"job_id"`
    ImageID     string                 `json:"image_id"`
    UserID      string                 `json:"user_id"`
    BucketName  string                 `json:"bucket_name"`
    ObjectKey   string                 `json:"object_key"`
    Operations  []Operation            `json:"operations"`
    Priority    int                    `json:"priority"`
    Metadata    map[string]interface{} `json:"metadata"`
}

type Operation struct {
    Type       string                 `json:"type"` // thumbnail, optimize, convert
    Parameters map[string]interface{} `json:"parameters"`
}
```

## Lambda Functions

### Upload Handler

```go
// Lambda para manejar uploads
func UploadHandler(ctx context.Context, request events.APIGatewayProxyRequest) (
    events.APIGatewayProxyResponse, error) {
    
    // Parsear request
    var uploadRequest UploadRequest
    if err := json.Unmarshal([]byte(request.Body), &uploadRequest); err != nil {
        return errorResponse(400, "Invalid request"), nil
    }
    
    // Validar usuario y cuotas
    userID := request.RequestContext.Authorizer["userID"].(string)
    if err := validateUserQuota(ctx, userID, uploadRequest.FileSize); err != nil {
        return errorResponse(403, "Quota exceeded"), nil
    }
    
    // Generar presigned URL
    imageID := uuid.New().String()
    objectKey := fmt.Sprintf("uploads/%s/%s/%s", userID, imageID, 
        uploadRequest.FileName)
    
    presignedURL, err := generatePresignedUploadURL(ctx, objectKey, 
        uploadRequest.ContentType)
    if err != nil {
        return errorResponse(500, "Failed to generate upload URL"), nil
    }
    
    // Crear entrada en DynamoDB
    image := &Image{
        UserID:   userID,
        ImageID:  imageID,
        FileName: uploadRequest.FileName,
        FileSize: uploadRequest.FileSize,
        MimeType: uploadRequest.ContentType,
        Status:   "pending",
        CreatedAt: time.Now(),
    }
    
    if err := saveImage(ctx, image); err != nil {
        return errorResponse(500, "Failed to save image metadata"), nil
    }
    
    // Responder con URL y metadata
    response := UploadResponse{
        ImageID:      imageID,
        UploadURL:    presignedURL,
        ExpiresIn:    300, // 5 minutos
    }
    
    return jsonResponse(200, response), nil
}
```

### Image Processor

```go
// Lambda para procesar imágenes
func ProcessImageHandler(ctx context.Context, sqsEvent events.SQSEvent) error {
    for _, message := range sqsEvent.Records {
        var job ProcessingJob
        if err := json.Unmarshal([]byte(message.Body), &job); err != nil {
            log.Printf("Failed to parse message: %v", err)
            continue
        }
        
        if err := processImage(ctx, job); err != nil {
            log.Printf("Failed to process image %s: %v", job.ImageID, err)
            // El mensaje volverá a la cola
            return err
        }
    }
    
    return nil
}

func processImage(ctx context.Context, job ProcessingJob) error {
    // Descargar imagen original
    imageData, err := downloadFromS3(ctx, job.BucketName, job.ObjectKey)
    if err != nil {
        return fmt.Errorf("failed to download image: %w", err)
    }
    
    // Decodificar imagen
    img, format, err := image.Decode(bytes.NewReader(imageData))
    if err != nil {
        return fmt.Errorf("failed to decode image: %w", err)
    }
    
    versions := make(map[string]Version)
    
    // Procesar cada operación
    for _, op := range job.Operations {
        switch op.Type {
        case "thumbnail":
            version, err := generateThumbnail(ctx, img, op.Parameters)
            if err != nil {
                return err
            }
            versions[op.Type] = version
            
        case "optimize":
            version, err := optimizeImage(ctx, img, format, op.Parameters)
            if err != nil {
                return err
            }
            versions["optimized"] = version
            
        case "convert":
            targetFormat := op.Parameters["format"].(string)
            version, err := convertFormat(ctx, img, targetFormat)
            if err != nil {
                return err
            }
            versions[targetFormat] = version
        }
    }
    
    // Actualizar metadata en DynamoDB
    if err := updateImageVersions(ctx, job.UserID, job.ImageID, versions); err != nil {
        return err
    }
    
    // Enviar notificación
    if err := sendCompletionNotification(ctx, job); err != nil {
        log.Printf("Failed to send notification: %v", err)
    }
    
    return nil
}
```

### Cleanup Function

```go
// Lambda scheduled para limpieza
func CleanupHandler(ctx context.Context) error {
    // Buscar imágenes marcadas para eliminación
    images, err := getImagesForDeletion(ctx)
    if err != nil {
        return err
    }
    
    for _, img := range images {
        // Eliminar de S3
        if err := deleteImageFiles(ctx, img); err != nil {
            log.Printf("Failed to delete files for image %s: %v", 
                img.ImageID, err)
            continue
        }
        
        // Actualizar quotas del usuario
        if err := updateUserQuota(ctx, img.UserID, -img.FileSize); err != nil {
            log.Printf("Failed to update quota: %v", err)
        }
        
        // Eliminar de DynamoDB
        if err := deleteImageRecord(ctx, img); err != nil {
            log.Printf("Failed to delete record: %v", err)
        }
    }
    
    return nil
}
```

## API Gateway Configuration

```yaml
openapi: 3.0.0
info:
  title: Image Processing API
  version: 1.0.0

paths:
  /images/upload:
    post:
      summary: Request image upload
      security:
        - ApiKeyAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UploadRequest'
      responses:
        '200':
          description: Upload URL generated
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/UploadResponse'
                
  /images/{imageId}:
    get:
      summary: Get image metadata
      parameters:
        - in: path
          name: imageId
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Image metadata
          
  /images:
    get:
      summary: List user images
      parameters:
        - in: query
          name: limit
          schema:
            type: integer
            default: 20
        - in: query
          name: lastKey
          schema:
            type: string
      responses:
        '200':
          description: List of images
```

## Configuración de Servicios

### S3 Bucket Configuration

```go
func setupS3Bucket(ctx context.Context) error {
    // Configurar lifecycle rules
    lifecycleRules := []types.LifecycleRule{
        {
            ID:     aws.String("delete-temp-uploads"),
            Status: types.ExpirationStatusEnabled,
            Filter: &types.LifecycleRuleFilter{
                Prefix: aws.String("uploads/"),
            },
            Expiration: &types.LifecycleExpiration{
                Days: 1,
            },
        },
        {
            ID:     aws.String("archive-old-images"),
            Status: types.ExpirationStatusEnabled,
            Transitions: []types.Transition{
                {
                    Days:         90,
                    StorageClass: types.TransitionStorageClassGlacier,
                },
            },
        },
    }
    
    // Configurar CORS
    corsRules := []types.CORSRule{
        {
            AllowedHeaders: []string{"*"},
            AllowedMethods: []string{"GET", "PUT"},
            AllowedOrigins: []string{"https://example.com"},
            ExposeHeaders:  []string{"ETag"},
            MaxAgeSeconds:  3000,
        },
    }
    
    return nil
}
```

### DynamoDB Indexes

```go
// Global Secondary Indexes
var GSIs = []types.GlobalSecondaryIndex{
    {
        IndexName: aws.String("status-created_at-index"),
        Keys: []types.KeySchemaElement{
            {
                AttributeName: aws.String("status_gsi"),
                KeyType:       types.KeyTypeHash,
            },
            {
                AttributeName: aws.String("created_at"),
                KeyType:       types.KeyTypeRange,
            },
        },
        Projection: &types.Projection{
            ProjectionType: types.ProjectionTypeAll,
        },
    },
    {
        IndexName: aws.String("user-created_at-index"),
        Keys: []types.KeySchemaElement{
            {
                AttributeName: aws.String("user_id"),
                KeyType:       types.KeyTypeHash,
            },
            {
                AttributeName: aws.String("created_at"),
                KeyType:       types.KeyTypeRange,
            },
        },
        Projection: &types.Projection{
            ProjectionType: types.ProjectionTypeKeys,
        },
    },
}
```

## Deployment

### Serverless Framework

```yaml
service: image-processing-system

provider:
  name: aws
  runtime: go1.x
  stage: ${opt:stage, 'dev'}
  region: us-east-1
  environment:
    IMAGES_BUCKET: ${self:service}-images-${self:provider.stage}
    IMAGES_TABLE: ${self:service}-images-${self:provider.stage}
    PROCESSING_QUEUE: ${self:service}-queue-${self:provider.stage}

functions:
  uploadHandler:
    handler: bin/upload
    events:
      - http:
          path: /images/upload
          method: post
          authorizer: aws_iam
          
  processImage:
    handler: bin/process
    events:
      - sqs:
          arn:
            Fn::GetAtt:
              - ProcessingQueue
              - Arn
          batchSize: 5
    timeout: 300
    memorySize: 1024
    
  cleanup:
    handler: bin/cleanup
    events:
      - schedule: rate(1 day)

resources:
  Resources:
    ImagesBucket:
      Type: AWS::S3::Bucket
      Properties:
        BucketName: ${self:provider.environment.IMAGES_BUCKET}
        PublicAccessBlockConfiguration:
          BlockPublicAcls: true
          BlockPublicPolicy: true
          IgnorePublicAcls: true
          RestrictPublicBuckets: true
          
    ImagesTable:
      Type: AWS::DynamoDB::Table
      Properties:
        TableName: ${self:provider.environment.IMAGES_TABLE}
        AttributeDefinitions:
          - AttributeName: user_id
            AttributeType: S
          - AttributeName: image_id
            AttributeType: S
          - AttributeName: status_gsi
            AttributeType: S
          - AttributeName: created_at
            AttributeType: S
        KeySchema:
          - AttributeName: user_id
            KeyType: HASH
          - AttributeName: image_id
            KeyType: RANGE
        BillingMode: PAY_PER_REQUEST
```

## Ejemplo de Uso

```go
// Cliente SDK
client := NewImageProcessingClient("https://api.example.com", apiKey)

// Upload imagen
uploadReq := &UploadRequest{
    FileName:    "vacation.jpg",
    FileSize:    1024000,
    ContentType: "image/jpeg",
}

uploadResp, err := client.RequestUpload(ctx, uploadReq)
if err != nil {
    log.Fatal(err)
}

// Subir archivo a S3
file, _ := os.Open("vacation.jpg")
defer file.Close()

req, _ := http.NewRequest("PUT", uploadResp.UploadURL, file)
req.Header.Set("Content-Type", "image/jpeg")

resp, err := http.DefaultClient.Do(req)
if err != nil {
    log.Fatal(err)
}

// Esperar procesamiento
image, err := client.WaitForProcessing(ctx, uploadResp.ImageID, 
    5*time.Minute)
if err != nil {
    log.Fatal(err)
}

// Obtener URLs de versiones
fmt.Printf("Original: %s\n", image.Versions["original"].CDNUrl)
fmt.Printf("Thumbnail: %s\n", image.Versions["thumbnail"].CDNUrl)
fmt.Printf("Optimized: %s\n", image.Versions["optimized"].CDNUrl)
```

## Puntos Extra

1. **Rekognition Integration**: Detectar objetos y caras
2. **ElasticSearch**: Búsqueda avanzada de imágenes
3. **Step Functions**: Workflows complejos de procesamiento
4. **EventBridge**: Eventos en tiempo real
5. **CloudFormation/CDK**: Infrastructure as Code completa
6. **Cost Optimization**: Análisis y optimización de costos
7. **Multi-region**: Replicación global
8. **ML Integration**: Clasificación automática con SageMaker