# Módulo 10: Integración con AWS

## Introducción

Amazon Web Services (AWS) ofrece una amplia gama de servicios en la nube. Este módulo cubre la integración con los servicios más comunes usando el AWS SDK para Go v2.

## Configuración del AWS SDK v2

### Instalación

```bash
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/s3
go get github.com/aws/aws-sdk-go-v2/service/dynamodb
go get github.com/aws/aws-sdk-go-v2/service/sqs
go get github.com/aws/aws-sdk-go-v2/service/sns
go get github.com/aws/aws-sdk-go-v2/service/lambda
```

### Configuración Básica

```go
import (
    "context"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/credentials"
)

// Configuración por defecto (usa ~/.aws/credentials)
func NewAWSConfig(ctx context.Context) (aws.Config, error) {
    cfg, err := config.LoadDefaultConfig(ctx)
    if err != nil {
        return aws.Config{}, fmt.Errorf("unable to load SDK config: %w", err)
    }
    return cfg, nil
}

// Configuración con credenciales explícitas
func NewAWSConfigWithCredentials(ctx context.Context, accessKey, secretKey, 
    region string) (aws.Config, error) {
    
    cfg, err := config.LoadDefaultConfig(ctx,
        config.WithRegion(region),
        config.WithCredentialsProvider(
            credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
        ),
    )
    if err != nil {
        return aws.Config{}, err
    }
    return cfg, nil
}

// Configuración con assume role
func NewAWSConfigWithRole(ctx context.Context, roleARN string) (aws.Config, error) {
    cfg, err := config.LoadDefaultConfig(ctx)
    if err != nil {
        return aws.Config{}, err
    }
    
    stsClient := sts.NewFromConfig(cfg)
    provider := stscreds.NewAssumeRoleProvider(stsClient, roleARN)
    
    cfg.Credentials = aws.NewCredentialsCache(provider)
    return cfg, nil
}
```

## S3 - Simple Storage Service

### Cliente S3

```go
import (
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type S3Client struct {
    client *s3.Client
    bucket string
}

func NewS3Client(cfg aws.Config, bucket string) *S3Client {
    return &S3Client{
        client: s3.NewFromConfig(cfg),
        bucket: bucket,
    }
}
```

### Operaciones Básicas

```go
// Upload de archivo
func (s *S3Client) UploadFile(ctx context.Context, key string, 
    reader io.Reader) error {
    
    _, err := s.client.PutObject(ctx, &s3.PutObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
        Body:   reader,
    })
    
    return err
}

// Upload con metadata
func (s *S3Client) UploadWithMetadata(ctx context.Context, key string,
    reader io.Reader, contentType string, metadata map[string]string) error {
    
    input := &s3.PutObjectInput{
        Bucket:      aws.String(s.bucket),
        Key:         aws.String(key),
        Body:        reader,
        ContentType: aws.String(contentType),
        Metadata:    metadata,
    }
    
    // Configurar storage class
    input.StorageClass = types.StorageClassStandardIa
    
    // Configurar encriptación
    input.ServerSideEncryption = types.ServerSideEncryptionAes256
    
    _, err := s.client.PutObject(ctx, input)
    return err
}

// Download de archivo
func (s *S3Client) DownloadFile(ctx context.Context, key string,
    writer io.Writer) error {
    
    result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
    })
    if err != nil {
        return err
    }
    defer result.Body.Close()
    
    _, err = io.Copy(writer, result.Body)
    return err
}

// Listar objetos
func (s *S3Client) ListObjects(ctx context.Context, prefix string) ([]types.Object, error) {
    var objects []types.Object
    
    paginator := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
        Bucket: aws.String(s.bucket),
        Prefix: aws.String(prefix),
    })
    
    for paginator.HasMorePages() {
        page, err := paginator.NextPage(ctx)
        if err != nil {
            return nil, err
        }
        
        objects = append(objects, page.Contents...)
    }
    
    return objects, nil
}

// Generar URL pre-firmada
func (s *S3Client) GeneratePresignedURL(ctx context.Context, key string,
    expiry time.Duration) (string, error) {
    
    presignClient := s3.NewPresignClient(s.client)
    
    request, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
    }, func(opts *s3.PresignOptions) {
        opts.Expires = expiry
    })
    
    if err != nil {
        return "", err
    }
    
    return request.URL, nil
}

// Multipart upload para archivos grandes
func (s *S3Client) MultipartUpload(ctx context.Context, key string,
    reader io.Reader, partSize int64) error {
    
    // Iniciar multipart upload
    createResp, err := s.client.CreateMultipartUpload(ctx,
        &s3.CreateMultipartUploadInput{
            Bucket: aws.String(s.bucket),
            Key:    aws.String(key),
        })
    if err != nil {
        return err
    }
    
    uploadID := createResp.UploadId
    var parts []types.CompletedPart
    partNumber := int32(1)
    
    // Upload por partes
    buffer := make([]byte, partSize)
    for {
        n, err := reader.Read(buffer)
        if err == io.EOF {
            break
        }
        if err != nil {
            // Abortar upload
            s.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
                Bucket:   aws.String(s.bucket),
                Key:      aws.String(key),
                UploadId: uploadID,
            })
            return err
        }
        
        // Upload parte
        uploadResult, err := s.client.UploadPart(ctx, &s3.UploadPartInput{
            Bucket:     aws.String(s.bucket),
            Key:        aws.String(key),
            PartNumber: aws.Int32(partNumber),
            UploadId:   uploadID,
            Body:       bytes.NewReader(buffer[:n]),
        })
        if err != nil {
            return err
        }
        
        parts = append(parts, types.CompletedPart{
            ETag:       uploadResult.ETag,
            PartNumber: aws.Int32(partNumber),
        })
        
        partNumber++
    }
    
    // Completar upload
    _, err = s.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
        Bucket:   aws.String(s.bucket),
        Key:      aws.String(key),
        UploadId: uploadID,
        MultipartUpload: &types.CompletedMultipartUpload{
            Parts: parts,
        },
    })
    
    return err
}
```

## DynamoDB

### Cliente DynamoDB

```go
import (
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    "github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
)

type DynamoDBClient struct {
    client *dynamodb.Client
}

func NewDynamoDBClient(cfg aws.Config) *DynamoDBClient {
    return &DynamoDBClient{
        client: dynamodb.NewFromConfig(cfg),
    }
}
```

### Operaciones CRUD

```go
// Modelo de ejemplo
type User struct {
    ID        string    `dynamodbav:"id"`
    Email     string    `dynamodbav:"email"`
    Name      string    `dynamodbav:"name"`
    CreatedAt time.Time `dynamodbav:"created_at"`
    Active    bool      `dynamodbav:"active"`
}

// Crear item
func (d *DynamoDBClient) CreateUser(ctx context.Context, user *User) error {
    item, err := attributevalue.MarshalMap(user)
    if err != nil {
        return fmt.Errorf("failed to marshal user: %w", err)
    }
    
    _, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
        TableName: aws.String("users"),
        Item:      item,
        // Condición para evitar sobrescribir
        ConditionExpression: aws.String("attribute_not_exists(id)"),
    })
    
    return err
}

// Obtener item
func (d *DynamoDBClient) GetUser(ctx context.Context, id string) (*User, error) {
    result, err := d.client.GetItem(ctx, &dynamodb.GetItemInput{
        TableName: aws.String("users"),
        Key: map[string]types.AttributeValue{
            "id": &types.AttributeValueMemberS{Value: id},
        },
    })
    if err != nil {
        return nil, err
    }
    
    if result.Item == nil {
        return nil, fmt.Errorf("user not found")
    }
    
    var user User
    err = attributevalue.UnmarshalMap(result.Item, &user)
    if err != nil {
        return nil, fmt.Errorf("failed to unmarshal user: %w", err)
    }
    
    return &user, nil
}

// Query con índice secundario
func (d *DynamoDBClient) GetUsersByEmail(ctx context.Context, 
    email string) ([]*User, error) {
    
    // Usar expression builder
    expr, err := expression.NewBuilder().
        WithKeyCondition(
            expression.Key("email").Equal(expression.Value(email)),
        ).
        Build()
    if err != nil {
        return nil, err
    }
    
    result, err := d.client.Query(ctx, &dynamodb.QueryInput{
        TableName:                 aws.String("users"),
        IndexName:                 aws.String("email-index"),
        ExpressionAttributeNames:  expr.Names(),
        ExpressionAttributeValues: expr.Values(),
        KeyConditionExpression:    expr.KeyCondition(),
    })
    if err != nil {
        return nil, err
    }
    
    var users []*User
    err = attributevalue.UnmarshalListOfMaps(result.Items, &users)
    return users, err
}

// Update con expressions
func (d *DynamoDBClient) UpdateUser(ctx context.Context, id string,
    updates map[string]interface{}) error {
    
    // Construir update expression
    update := expression.UpdateBuilder{}
    for key, value := range updates {
        update = update.Set(expression.Name(key), expression.Value(value))
    }
    
    expr, err := expression.NewBuilder().
        WithUpdate(update).
        WithCondition(expression.Name("id").AttributeExists()).
        Build()
    if err != nil {
        return err
    }
    
    _, err = d.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
        TableName: aws.String("users"),
        Key: map[string]types.AttributeValue{
            "id": &types.AttributeValueMemberS{Value: id},
        },
        ExpressionAttributeNames:  expr.Names(),
        ExpressionAttributeValues: expr.Values(),
        UpdateExpression:          expr.Update(),
        ConditionExpression:       expr.Condition(),
    })
    
    return err
}

// Batch operations
func (d *DynamoDBClient) BatchGetUsers(ctx context.Context, 
    ids []string) ([]*User, error) {
    
    var keys []map[string]types.AttributeValue
    for _, id := range ids {
        keys = append(keys, map[string]types.AttributeValue{
            "id": &types.AttributeValueMemberS{Value: id},
        })
    }
    
    result, err := d.client.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
        RequestItems: map[string]types.KeysAndAttributes{
            "users": {
                Keys: keys,
            },
        },
    })
    if err != nil {
        return nil, err
    }
    
    var users []*User
    err = attributevalue.UnmarshalListOfMaps(result.Responses["users"], &users)
    return users, err
}

// Transacciones
func (d *DynamoDBClient) TransferCredits(ctx context.Context,
    fromUserID, toUserID string, amount int) error {
    
    _, err := d.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
        TransactItems: []types.TransactWriteItem{
            {
                Update: &types.Update{
                    TableName: aws.String("users"),
                    Key: map[string]types.AttributeValue{
                        "id": &types.AttributeValueMemberS{Value: fromUserID},
                    },
                    UpdateExpression: aws.String("SET credits = credits - :amount"),
                    ConditionExpression: aws.String("credits >= :amount"),
                    ExpressionAttributeValues: map[string]types.AttributeValue{
                        ":amount": &types.AttributeValueMemberN{
                            Value: strconv.Itoa(amount),
                        },
                    },
                },
            },
            {
                Update: &types.Update{
                    TableName: aws.String("users"),
                    Key: map[string]types.AttributeValue{
                        "id": &types.AttributeValueMemberS{Value: toUserID},
                    },
                    UpdateExpression: aws.String("SET credits = credits + :amount"),
                    ExpressionAttributeValues: map[string]types.AttributeValue{
                        ":amount": &types.AttributeValueMemberN{
                            Value: strconv.Itoa(amount),
                        },
                    },
                },
            },
        },
    })
    
    return err
}
```

## SQS - Simple Queue Service

### Cliente SQS

```go
import (
    "github.com/aws/aws-sdk-go-v2/service/sqs"
)

type SQSClient struct {
    client   *sqs.Client
    queueURL string
}

func NewSQSClient(cfg aws.Config, queueName string) (*SQSClient, error) {
    client := sqs.NewFromConfig(cfg)
    
    // Obtener URL de la cola
    result, err := client.GetQueueUrl(context.Background(), &sqs.GetQueueUrlInput{
        QueueName: aws.String(queueName),
    })
    if err != nil {
        return nil, err
    }
    
    return &SQSClient{
        client:   client,
        queueURL: *result.QueueUrl,
    }, nil
}
```

### Operaciones con Mensajes

```go
// Enviar mensaje
func (s *SQSClient) SendMessage(ctx context.Context, body string,
    attributes map[string]string) error {
    
    msgAttributes := make(map[string]types.MessageAttributeValue)
    for key, value := range attributes {
        msgAttributes[key] = types.MessageAttributeValue{
            DataType:    aws.String("String"),
            StringValue: aws.String(value),
        }
    }
    
    _, err := s.client.SendMessage(ctx, &sqs.SendMessageInput{
        QueueUrl:          aws.String(s.queueURL),
        MessageBody:       aws.String(body),
        MessageAttributes: msgAttributes,
    })
    
    return err
}

// Enviar mensajes en batch
func (s *SQSClient) SendMessageBatch(ctx context.Context,
    messages []Message) error {
    
    var entries []types.SendMessageBatchRequestEntry
    
    for i, msg := range messages {
        entry := types.SendMessageBatchRequestEntry{
            Id:          aws.String(fmt.Sprintf("%d", i)),
            MessageBody: aws.String(msg.Body),
        }
        
        if msg.DelaySeconds > 0 {
            entry.DelaySeconds = msg.DelaySeconds
        }
        
        entries = append(entries, entry)
    }
    
    // Enviar en lotes de 10 (límite de AWS)
    for i := 0; i < len(entries); i += 10 {
        end := i + 10
        if end > len(entries) {
            end = len(entries)
        }
        
        _, err := s.client.SendMessageBatch(ctx, &sqs.SendMessageBatchInput{
            QueueUrl: aws.String(s.queueURL),
            Entries:  entries[i:end],
        })
        if err != nil {
            return err
        }
    }
    
    return nil
}

// Recibir mensajes
func (s *SQSClient) ReceiveMessages(ctx context.Context,
    maxMessages int32) ([]types.Message, error) {
    
    result, err := s.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
        QueueUrl:              aws.String(s.queueURL),
        MaxNumberOfMessages:   maxMessages,
        WaitTimeSeconds:       20, // Long polling
        MessageAttributeNames: []string{"All"},
        AttributeNames:        []string{"All"},
    })
    if err != nil {
        return nil, err
    }
    
    return result.Messages, nil
}

// Worker para procesar mensajes
func (s *SQSClient) StartWorker(ctx context.Context,
    handler func(message types.Message) error) error {
    
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
            messages, err := s.ReceiveMessages(ctx, 10)
            if err != nil {
                log.Printf("Error receiving messages: %v", err)
                continue
            }
            
            for _, msg := range messages {
                if err := handler(msg); err != nil {
                    log.Printf("Error processing message: %v", err)
                    // Mensaje volverá a la cola después del visibility timeout
                    continue
                }
                
                // Eliminar mensaje procesado
                _, err = s.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
                    QueueUrl:      aws.String(s.queueURL),
                    ReceiptHandle: msg.ReceiptHandle,
                })
                if err != nil {
                    log.Printf("Error deleting message: %v", err)
                }
            }
        }
    }
}
```

## Lambda

### Invocación de Funciones Lambda

```go
import (
    "github.com/aws/aws-sdk-go-v2/service/lambda"
)

type LambdaClient struct {
    client *lambda.Client
}

func NewLambdaClient(cfg aws.Config) *LambdaClient {
    return &LambdaClient{
        client: lambda.NewFromConfig(cfg),
    }
}

// Invocar función síncrona
func (l *LambdaClient) InvokeSync(ctx context.Context, functionName string,
    payload interface{}) ([]byte, error) {
    
    payloadBytes, err := json.Marshal(payload)
    if err != nil {
        return nil, err
    }
    
    result, err := l.client.Invoke(ctx, &lambda.InvokeInput{
        FunctionName: aws.String(functionName),
        Payload:      payloadBytes,
    })
    if err != nil {
        return nil, err
    }
    
    if result.FunctionError != nil {
        return nil, fmt.Errorf("lambda function error: %s", *result.FunctionError)
    }
    
    return result.Payload, nil
}

// Invocar función asíncrona
func (l *LambdaClient) InvokeAsync(ctx context.Context, functionName string,
    payload interface{}) error {
    
    payloadBytes, err := json.Marshal(payload)
    if err != nil {
        return err
    }
    
    _, err = l.client.Invoke(ctx, &lambda.InvokeInput{
        FunctionName:   aws.String(functionName),
        InvocationType: types.InvocationTypeEvent, // Asíncrono
        Payload:        payloadBytes,
    })
    
    return err
}
```

### Lambda Handler

```go
import (
    "github.com/aws/aws-lambda-go/lambda"
)

type Event struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}

type Response struct {
    Message string `json:"message"`
    Success bool   `json:"success"`
}

func HandleRequest(ctx context.Context, event Event) (Response, error) {
    // Procesar evento
    if event.Name == "" {
        return Response{}, fmt.Errorf("name is required")
    }
    
    return Response{
        Message: fmt.Sprintf("Hello %s, you are %d years old", event.Name, event.Age),
        Success: true,
    }, nil
}

func main() {
    lambda.Start(HandleRequest)
}
```

## SNS - Simple Notification Service

### Cliente SNS

```go
import (
    "github.com/aws/aws-sdk-go-v2/service/sns"
)

type SNSClient struct {
    client *sns.Client
}

func NewSNSClient(cfg aws.Config) *SNSClient {
    return &SNSClient{
        client: sns.NewFromConfig(cfg),
    }
}

// Publicar en topic
func (s *SNSClient) PublishToTopic(ctx context.Context, topicArn string,
    message string, attributes map[string]string) error {
    
    msgAttributes := make(map[string]types.MessageAttributeValue)
    for key, value := range attributes {
        msgAttributes[key] = types.MessageAttributeValue{
            DataType:    aws.String("String"),
            StringValue: aws.String(value),
        }
    }
    
    _, err := s.client.Publish(ctx, &sns.PublishInput{
        TopicArn:          aws.String(topicArn),
        Message:           aws.String(message),
        MessageAttributes: msgAttributes,
    })
    
    return err
}

// Enviar SMS
func (s *SNSClient) SendSMS(ctx context.Context, phoneNumber, message string) error {
    _, err := s.client.Publish(ctx, &sns.PublishInput{
        PhoneNumber: aws.String(phoneNumber),
        Message:     aws.String(message),
    })
    
    return err
}

// Crear suscripción
func (s *SNSClient) Subscribe(ctx context.Context, topicArn, protocol,
    endpoint string) (*string, error) {
    
    result, err := s.client.Subscribe(ctx, &sns.SubscribeInput{
        TopicArn: aws.String(topicArn),
        Protocol: aws.String(protocol), // email, sms, https, sqs
        Endpoint: aws.String(endpoint),
    })
    if err != nil {
        return nil, err
    }
    
    return result.SubscriptionArn, nil
}
```

## Secrets Manager

```go
import (
    "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type SecretsClient struct {
    client *secretsmanager.Client
}

func NewSecretsClient(cfg aws.Config) *SecretsClient {
    return &SecretsClient{
        client: secretsmanager.NewFromConfig(cfg),
    }
}

// Obtener secreto
func (s *SecretsClient) GetSecret(ctx context.Context, 
    secretName string) (string, error) {
    
    result, err := s.client.GetSecretValue(ctx, 
        &secretsmanager.GetSecretValueInput{
            SecretId: aws.String(secretName),
        })
    if err != nil {
        return "", err
    }
    
    return *result.SecretString, nil
}

// Cache de secretos
type SecretsCache struct {
    client *SecretsClient
    cache  sync.Map
    ttl    time.Duration
}

type cachedSecret struct {
    value     string
    expiresAt time.Time
}

func (c *SecretsCache) GetSecret(ctx context.Context, 
    secretName string) (string, error) {
    
    // Verificar cache
    if cached, ok := c.cache.Load(secretName); ok {
        secret := cached.(cachedSecret)
        if time.Now().Before(secret.expiresAt) {
            return secret.value, nil
        }
    }
    
    // Obtener de AWS
    value, err := c.client.GetSecret(ctx, secretName)
    if err != nil {
        return "", err
    }
    
    // Guardar en cache
    c.cache.Store(secretName, cachedSecret{
        value:     value,
        expiresAt: time.Now().Add(c.ttl),
    })
    
    return value, nil
}
```

## Best Practices

### Retry y Error Handling

```go
// Configurar retry personalizado
func NewAWSConfigWithRetry(ctx context.Context) (aws.Config, error) {
    cfg, err := config.LoadDefaultConfig(ctx,
        config.WithRetryer(func() aws.Retryer {
            return retry.AddWithMaxAttempts(
                retry.NewStandard(),
                5,
            )
        }),
    )
    
    return cfg, err
}

// Error handling específico
func HandleAWSError(err error) {
    var ae smithy.APIError
    if errors.As(err, &ae) {
        switch ae.ErrorCode() {
        case "NoSuchKey":
            log.Println("Object not found in S3")
        case "AccessDenied":
            log.Println("Access denied")
        case "ThrottlingException":
            log.Println("Request throttled, implement backoff")
        default:
            log.Printf("AWS API error: %s", ae.ErrorCode())
        }
    }
}
```

### Connection Pooling

```go
// HTTP client personalizado
func NewAWSConfigWithHTTPClient(ctx context.Context) (aws.Config, error) {
    httpClient := &http.Client{
        Timeout: 30 * time.Second,
        Transport: &http.Transport{
            MaxIdleConns:        100,
            MaxIdleConnsPerHost: 10,
            IdleConnTimeout:     90 * time.Second,
        },
    }
    
    cfg, err := config.LoadDefaultConfig(ctx,
        config.WithHTTPClient(httpClient),
    )
    
    return cfg, err
}
```

### Monitoring

```go
// Middleware para métricas
func MetricsMiddleware(next middleware.Handler) middleware.Handler {
    return middleware.HandlerFunc(
        func(ctx context.Context, input middleware.Input) (
            output middleware.Output, metadata middleware.Metadata, err error) {
            
            start := time.Now()
            service := middleware.GetServiceID(ctx)
            operation := middleware.GetOperationName(ctx)
            
            output, metadata, err = next.Handle(ctx, input)
            
            duration := time.Since(start)
            
            // Registrar métricas
            awsRequestDuration.WithLabelValues(service, operation).
                Observe(duration.Seconds())
            
            if err != nil {
                awsRequestErrors.WithLabelValues(service, operation).Inc()
            }
            
            return output, metadata, err
        },
    )
}

// Aplicar middleware
func NewAWSConfigWithMetrics(ctx context.Context) (aws.Config, error) {
    cfg, err := config.LoadDefaultConfig(ctx)
    if err != nil {
        return aws.Config{}, err
    }
    
    cfg.APIOptions = append(cfg.APIOptions, func(stack *middleware.Stack) error {
        return stack.Initialize.Add(MetricsMiddleware, middleware.After)
    })
    
    return cfg, nil
}
```