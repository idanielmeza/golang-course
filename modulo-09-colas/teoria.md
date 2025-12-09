# Módulo 9: Colas y Mensajería

## Introducción

Los sistemas de colas y mensajería son fundamentales para construir aplicaciones escalables y resilientes. Permiten desacoplar componentes, manejar picos de carga y procesar tareas de manera asíncrona.

## Conceptos Fundamentales

### Message Queue vs Pub/Sub

**Message Queue (Cola de Mensajes)**
- Un mensaje es consumido por un solo consumidor
- Orden FIFO (generalmente)
- Ideal para distribución de trabajo

**Pub/Sub (Publicador/Suscriptor)**
- Un mensaje puede ser consumido por múltiples suscriptores
- Los suscriptores reciben todos los mensajes del topic
- Ideal para eventos y notificaciones

## RabbitMQ

### Instalación y Conexión

```go
import (
    "github.com/streadway/amqp"
)

type RabbitMQConnection struct {
    conn    *amqp.Connection
    channel *amqp.Channel
}

func NewRabbitMQConnection(url string) (*RabbitMQConnection, error) {
    conn, err := amqp.Dial(url)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
    }
    
    ch, err := conn.Channel()
    if err != nil {
        conn.Close()
        return nil, fmt.Errorf("failed to open channel: %w", err)
    }
    
    return &RabbitMQConnection{
        conn:    conn,
        channel: ch,
    }, nil
}

func (r *RabbitMQConnection) Close() {
    if r.channel != nil {
        r.channel.Close()
    }
    if r.conn != nil {
        r.conn.Close()
    }
}
```

### Producer (Publicador)

```go
type Producer struct {
    channel *amqp.Channel
    queue   string
}

func NewProducer(channel *amqp.Channel, queue string) (*Producer, error) {
    // Declarar cola
    _, err := channel.QueueDeclare(
        queue, // name
        true,  // durable
        false, // delete when unused
        false, // exclusive
        false, // no-wait
        nil,   // arguments
    )
    if err != nil {
        return nil, fmt.Errorf("failed to declare queue: %w", err)
    }
    
    return &Producer{
        channel: channel,
        queue:   queue,
    }, nil
}

func (p *Producer) Publish(message []byte) error {
    return p.channel.Publish(
        "",      // exchange
        p.queue, // routing key
        false,   // mandatory
        false,   // immediate
        amqp.Publishing{
            ContentType:  "application/json",
            Body:         message,
            DeliveryMode: amqp.Persistent, // Mensaje persistente
        },
    )
}

// Publicar con headers y propiedades
func (p *Producer) PublishWithOptions(message []byte, headers amqp.Table) error {
    return p.channel.Publish(
        "",
        p.queue,
        false,
        false,
        amqp.Publishing{
            Headers:      headers,
            ContentType:  "application/json",
            Body:         message,
            DeliveryMode: amqp.Persistent,
            Priority:     0,
            Expiration:   "3600000", // 1 hora en ms
        },
    )
}
```

### Consumer (Consumidor)

```go
type Consumer struct {
    channel  *amqp.Channel
    queue    string
    consumer string
}

func NewConsumer(channel *amqp.Channel, queue, consumer string) (*Consumer, error) {
    // Declarar cola
    _, err := channel.QueueDeclare(
        queue,
        true,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return nil, err
    }
    
    // Configurar QoS
    err = channel.Qos(
        1,     // prefetch count
        0,     // prefetch size
        false, // global
    )
    if err != nil {
        return nil, err
    }
    
    return &Consumer{
        channel:  channel,
        queue:    queue,
        consumer: consumer,
    }, nil
}

func (c *Consumer) Consume(handler func(delivery amqp.Delivery) error) error {
    msgs, err := c.channel.Consume(
        c.queue,
        c.consumer,
        false, // auto-ack
        false, // exclusive
        false, // no-local
        false, // no-wait
        nil,   // args
    )
    if err != nil {
        return err
    }
    
    for msg := range msgs {
        if err := handler(msg); err != nil {
            // Requeue en caso de error
            msg.Nack(false, true)
            log.Printf("Error processing message: %v", err)
        } else {
            // Acknowledge exitoso
            msg.Ack(false)
        }
    }
    
    return nil
}

// Consumer con retry y dead letter queue
func (c *Consumer) ConsumeWithRetry(handler func([]byte) error, maxRetries int) error {
    msgs, err := c.channel.Consume(c.queue, c.consumer, false, false, false, false, nil)
    if err != nil {
        return err
    }
    
    for msg := range msgs {
        retryCount := 0
        if count, ok := msg.Headers["x-retry-count"].(int); ok {
            retryCount = count
        }
        
        if err := handler(msg.Body); err != nil {
            if retryCount < maxRetries {
                // Republicar con contador incrementado
                headers := msg.Headers
                if headers == nil {
                    headers = make(amqp.Table)
                }
                headers["x-retry-count"] = retryCount + 1
                
                // Delay exponencial
                time.Sleep(time.Duration(math.Pow(2, float64(retryCount))) * time.Second)
                
                c.channel.Publish("", c.queue, false, false, amqp.Publishing{
                    Headers:     headers,
                    Body:        msg.Body,
                    ContentType: msg.ContentType,
                })
                
                msg.Ack(false)
            } else {
                // Enviar a dead letter queue
                msg.Nack(false, false)
            }
        } else {
            msg.Ack(false)
        }
    }
    
    return nil
}
```

### Exchange y Routing

```go
// Fanout Exchange (broadcast)
func SetupFanoutExchange(ch *amqp.Channel, exchange string) error {
    return ch.ExchangeDeclare(
        exchange,
        "fanout",
        true,
        false,
        false,
        false,
        nil,
    )
}

// Topic Exchange (routing por patrón)
func SetupTopicExchange(ch *amqp.Channel, exchange string) error {
    return ch.ExchangeDeclare(
        exchange,
        "topic",
        true,
        false,
        false,
        false,
        nil,
    )
}

// Publisher para Topic Exchange
type TopicPublisher struct {
    channel  *amqp.Channel
    exchange string
}

func (p *TopicPublisher) Publish(routingKey string, message []byte) error {
    return p.channel.Publish(
        p.exchange,
        routingKey, // ej: "orders.created", "orders.*.eu"
        false,
        false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        message,
        },
    )
}

// Consumer para Topic Exchange
func ConsumeFromTopic(ch *amqp.Channel, exchange, pattern string, 
    handler func([]byte) error) error {
    
    // Crear cola temporal
    q, err := ch.QueueDeclare("", false, true, true, false, nil)
    if err != nil {
        return err
    }
    
    // Bind cola al exchange con patrón
    err = ch.QueueBind(
        q.Name,
        pattern,  // ej: "orders.*", "orders.#.eu"
        exchange,
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    // Consumir mensajes
    msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
    if err != nil {
        return err
    }
    
    for msg := range msgs {
        if err := handler(msg.Body); err != nil {
            log.Printf("Error handling message: %v", err)
        }
    }
    
    return nil
}
```

## Apache Kafka

### Configuración y Conexión

```go
import (
    "github.com/Shopify/sarama"
)

type KafkaConfig struct {
    Brokers []string
    Version sarama.KafkaVersion
}

func NewKafkaConfig() *sarama.Config {
    config := sarama.NewConfig()
    config.Version = sarama.V2_6_0_0
    config.Consumer.Return.Errors = true
    config.Producer.Return.Successes = true
    config.Producer.RequiredAcks = sarama.WaitForAll
    config.Producer.Retry.Max = 5
    return config
}
```

### Kafka Producer

```go
type KafkaProducer struct {
    producer sarama.SyncProducer
    topic    string
}

func NewKafkaProducer(brokers []string, topic string) (*KafkaProducer, error) {
    config := NewKafkaConfig()
    
    producer, err := sarama.NewSyncProducer(brokers, config)
    if err != nil {
        return nil, fmt.Errorf("failed to create producer: %w", err)
    }
    
    return &KafkaProducer{
        producer: producer,
        topic:    topic,
    }, nil
}

func (p *KafkaProducer) Publish(key string, value []byte) error {
    msg := &sarama.ProducerMessage{
        Topic: p.topic,
        Key:   sarama.StringEncoder(key),
        Value: sarama.ByteEncoder(value),
    }
    
    partition, offset, err := p.producer.SendMessage(msg)
    if err != nil {
        return fmt.Errorf("failed to send message: %w", err)
    }
    
    log.Printf("Message sent to partition %d at offset %d", partition, offset)
    return nil
}

// Async Producer para alto rendimiento
type AsyncKafkaProducer struct {
    producer sarama.AsyncProducer
    topic    string
}

func NewAsyncKafkaProducer(brokers []string, topic string) (*AsyncKafkaProducer, error) {
    config := NewKafkaConfig()
    
    producer, err := sarama.NewAsyncProducer(brokers, config)
    if err != nil {
        return nil, err
    }
    
    // Manejar errores en goroutine
    go func() {
        for err := range producer.Errors() {
            log.Printf("Failed to produce message: %v", err)
        }
    }()
    
    return &AsyncKafkaProducer{
        producer: producer,
        topic:    topic,
    }, nil
}

func (p *AsyncKafkaProducer) Publish(key string, value []byte) {
    msg := &sarama.ProducerMessage{
        Topic: p.topic,
        Key:   sarama.StringEncoder(key),
        Value: sarama.ByteEncoder(value),
    }
    
    p.producer.Input() <- msg
}
```

### Kafka Consumer

```go
type KafkaConsumer struct {
    consumer sarama.ConsumerGroup
    topics   []string
    handler  sarama.ConsumerGroupHandler
}

// Consumer Group Handler
type ConsumerGroupHandler struct {
    process func(message *sarama.ConsumerMessage) error
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error { 
    return nil 
}

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error { 
    return nil 
}

func (h *ConsumerGroupHandler) ConsumeClaim(
    session sarama.ConsumerGroupSession, 
    claim sarama.ConsumerGroupClaim) error {
    
    for message := range claim.Messages() {
        if err := h.process(message); err != nil {
            log.Printf("Error processing message: %v", err)
            // En Kafka, no hay requeue automático
            continue
        }
        
        // Marcar mensaje como procesado
        session.MarkMessage(message, "")
    }
    
    return nil
}

func NewKafkaConsumer(brokers []string, group string, topics []string) (*KafkaConsumer, error) {
    config := NewKafkaConfig()
    config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
    config.Consumer.Offsets.Initial = sarama.OffsetNewest
    
    consumer, err := sarama.NewConsumerGroup(brokers, group, config)
    if err != nil {
        return nil, err
    }
    
    return &KafkaConsumer{
        consumer: consumer,
        topics:   topics,
    }, nil
}

func (c *KafkaConsumer) Consume(ctx context.Context, 
    handler func(*sarama.ConsumerMessage) error) error {
    
    consumerHandler := &ConsumerGroupHandler{
        process: handler,
    }
    
    for {
        err := c.consumer.Consume(ctx, c.topics, consumerHandler)
        if err != nil {
            return err
        }
        
        if ctx.Err() != nil {
            return ctx.Err()
        }
    }
}
```

## Redis como Cola

### Redis Pub/Sub

```go
import (
    "github.com/go-redis/redis/v8"
)

type RedisPubSub struct {
    client *redis.Client
}

func NewRedisPubSub(addr string) *RedisPubSub {
    client := redis.NewClient(&redis.Options{
        Addr: addr,
    })
    
    return &RedisPubSub{client: client}
}

// Publisher
func (r *RedisPubSub) Publish(ctx context.Context, channel string, message interface{}) error {
    return r.client.Publish(ctx, channel, message).Err()
}

// Subscriber
func (r *RedisPubSub) Subscribe(ctx context.Context, channels []string, 
    handler func(channel, message string)) error {
    
    pubsub := r.client.Subscribe(ctx, channels...)
    defer pubsub.Close()
    
    ch := pubsub.Channel()
    
    for msg := range ch {
        handler(msg.Channel, msg.Payload)
    }
    
    return nil
}
```

### Redis Streams

```go
// Producer para Redis Streams
func (r *RedisPubSub) AddToStream(ctx context.Context, stream string, 
    values map[string]interface{}) (string, error) {
    
    args := &redis.XAddArgs{
        Stream:       stream,
        MaxLen:       10000, // Limitar tamaño del stream
        MaxLenApprox: true,
        ID:           "*", // Auto-generar ID
        Values:       values,
    }
    
    return r.client.XAdd(ctx, args).Result()
}

// Consumer para Redis Streams
func (r *RedisPubSub) ConsumeStream(ctx context.Context, stream, group, consumer string,
    handler func(id string, values map[string]interface{}) error) error {
    
    // Crear consumer group
    err := r.client.XGroupCreateMkStream(ctx, stream, group, "0").Err()
    if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
        return err
    }
    
    for {
        messages, err := r.client.XReadGroup(ctx, &redis.XReadGroupArgs{
            Group:    group,
            Consumer: consumer,
            Streams:  []string{stream, ">"},
            Count:    10,
            Block:    0, // Block indefinidamente
        }).Result()
        
        if err != nil {
            return err
        }
        
        for _, message := range messages {
            for _, msg := range message.Messages {
                if err := handler(msg.ID, msg.Values); err != nil {
                    log.Printf("Error processing message %s: %v", msg.ID, err)
                    continue
                }
                
                // Acknowledge mensaje
                r.client.XAck(ctx, stream, group, msg.ID)
            }
        }
    }
}
```

## NATS

### NATS Básico

```go
import (
    "github.com/nats-io/nats.go"
)

type NATSClient struct {
    conn *nats.Conn
}

func NewNATSClient(url string) (*NATSClient, error) {
    nc, err := nats.Connect(url)
    if err != nil {
        return nil, err
    }
    
    return &NATSClient{conn: nc}, nil
}

// Publicar mensaje
func (n *NATSClient) Publish(subject string, data []byte) error {
    return n.conn.Publish(subject, data)
}

// Suscribirse a mensajes
func (n *NATSClient) Subscribe(subject string, 
    handler func(msg *nats.Msg)) (*nats.Subscription, error) {
    
    return n.conn.Subscribe(subject, handler)
}

// Request-Reply pattern
func (n *NATSClient) Request(subject string, data []byte, 
    timeout time.Duration) (*nats.Msg, error) {
    
    return n.conn.Request(subject, data, timeout)
}
```

### NATS Streaming

```go
import (
    "github.com/nats-io/stan.go"
)

type NATSStreaming struct {
    conn stan.Conn
}

func NewNATSStreaming(clusterID, clientID, url string) (*NATSStreaming, error) {
    sc, err := stan.Connect(clusterID, clientID, stan.NatsURL(url))
    if err != nil {
        return nil, err
    }
    
    return &NATSStreaming{conn: sc}, nil
}

// Publicar con acknowledgment
func (n *NATSStreaming) Publish(channel string, data []byte) error {
    return n.conn.Publish(channel, data)
}

// Suscripción durable
func (n *NATSStreaming) SubscribeDurable(channel, durableName string,
    handler func(msg *stan.Msg)) (stan.Subscription, error) {
    
    return n.conn.Subscribe(channel, handler,
        stan.DurableName(durableName),
        stan.SetManualAckMode(),
        stan.AckWait(60*time.Second),
    )
}

// Queue group subscription
func (n *NATSStreaming) QueueSubscribe(channel, queue string,
    handler func(msg *stan.Msg)) (stan.Subscription, error) {
    
    return n.conn.QueueSubscribe(channel, queue, handler,
        stan.SetManualAckMode(),
    )
}
```

## Patrones de Mensajería

### Worker Pool Pattern

```go
type WorkerPool struct {
    workers    int
    jobQueue   chan Job
    resultChan chan Result
    wg         sync.WaitGroup
}

type Job struct {
    ID      string
    Payload interface{}
}

type Result struct {
    JobID string
    Data  interface{}
    Error error
}

func NewWorkerPool(workers int, queueSize int) *WorkerPool {
    return &WorkerPool{
        workers:    workers,
        jobQueue:   make(chan Job, queueSize),
        resultChan: make(chan Result, queueSize),
    }
}

func (wp *WorkerPool) Start(ctx context.Context, processor func(Job) Result) {
    for i := 0; i < wp.workers; i++ {
        wp.wg.Add(1)
        go wp.worker(ctx, processor)
    }
}

func (wp *WorkerPool) worker(ctx context.Context, processor func(Job) Result) {
    defer wp.wg.Done()
    
    for {
        select {
        case <-ctx.Done():
            return
        case job := <-wp.jobQueue:
            result := processor(job)
            wp.resultChan <- result
        }
    }
}

func (wp *WorkerPool) Submit(job Job) {
    wp.jobQueue <- job
}

func (wp *WorkerPool) Results() <-chan Result {
    return wp.resultChan
}

func (wp *WorkerPool) Stop() {
    close(wp.jobQueue)
    wp.wg.Wait()
    close(wp.resultChan)
}
```

### Saga Pattern

```go
type Saga struct {
    steps []SagaStep
}

type SagaStep struct {
    Name        string
    Execute     func(context.Context, interface{}) error
    Compensate  func(context.Context, interface{}) error
}

func (s *Saga) Run(ctx context.Context, data interface{}) error {
    completedSteps := make([]SagaStep, 0)
    
    for _, step := range s.steps {
        if err := step.Execute(ctx, data); err != nil {
            // Rollback en orden inverso
            for i := len(completedSteps) - 1; i >= 0; i-- {
                if err := completedSteps[i].Compensate(ctx, data); err != nil {
                    log.Printf("Failed to compensate step %s: %v", 
                        completedSteps[i].Name, err)
                }
            }
            return fmt.Errorf("saga failed at step %s: %w", step.Name, err)
        }
        completedSteps = append(completedSteps, step)
    }
    
    return nil
}

// Ejemplo de uso
orderSaga := &Saga{
    steps: []SagaStep{
        {
            Name: "reserve_inventory",
            Execute: func(ctx context.Context, data interface{}) error {
                // Reservar inventario
                return nil
            },
            Compensate: func(ctx context.Context, data interface{}) error {
                // Liberar inventario
                return nil
            },
        },
        {
            Name: "charge_payment",
            Execute: func(ctx context.Context, data interface{}) error {
                // Cobrar pago
                return nil
            },
            Compensate: func(ctx context.Context, data interface{}) error {
                // Reembolsar pago
                return nil
            },
        },
    },
}
```

### Circuit Breaker para Mensajería

```go
type CircuitBreaker struct {
    maxFailures  int
    resetTimeout time.Duration
    
    mu           sync.Mutex
    failures     int
    lastFailTime time.Time
    state        string // "closed", "open", "half-open"
}

func (cb *CircuitBreaker) Call(fn func() error) error {
    cb.mu.Lock()
    defer cb.mu.Unlock()
    
    // Check state
    if cb.state == "open" {
        if time.Since(cb.lastFailTime) > cb.resetTimeout {
            cb.state = "half-open"
            cb.failures = 0
        } else {
            return fmt.Errorf("circuit breaker is open")
        }
    }
    
    // Execute function
    err := fn()
    
    if err != nil {
        cb.failures++
        cb.lastFailTime = time.Now()
        
        if cb.failures >= cb.maxFailures {
            cb.state = "open"
        }
        return err
    }
    
    // Success
    if cb.state == "half-open" {
        cb.state = "closed"
    }
    cb.failures = 0
    
    return nil
}
```

## Monitoring y Métricas

```go
type QueueMetrics struct {
    messagesPublished   prometheus.Counter
    messagesConsumed    prometheus.Counter
    messageProcessTime  prometheus.Histogram
    queueDepth         prometheus.Gauge
    consumerLag        prometheus.Gauge
}

func NewQueueMetrics() *QueueMetrics {
    return &QueueMetrics{
        messagesPublished: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "queue_messages_published_total",
            Help: "Total number of messages published",
        }),
        messagesConsumed: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "queue_messages_consumed_total",
            Help: "Total number of messages consumed",
        }),
        messageProcessTime: prometheus.NewHistogram(prometheus.HistogramOpts{
            Name:    "queue_message_process_duration_seconds",
            Help:    "Time taken to process a message",
            Buckets: prometheus.DefBuckets,
        }),
        queueDepth: prometheus.NewGauge(prometheus.GaugeOpts{
            Name: "queue_depth",
            Help: "Current number of messages in queue",
        }),
        consumerLag: prometheus.NewGauge(prometheus.GaugeOpts{
            Name: "queue_consumer_lag",
            Help: "Consumer lag in messages",
        }),
    }
}

// Wrapper para medir tiempo de procesamiento
func (m *QueueMetrics) MeasureProcessing(fn func() error) error {
    start := time.Now()
    err := fn()
    m.messageProcessTime.Observe(time.Since(start).Seconds())
    return err
}
```