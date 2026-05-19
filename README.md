```mermaid
flowchart TD
    Client[Web/Mobile Client] -->|HTTP Request| OrderAPI[Order Service API]
    
    subgraph OrderService [Order Service]
        OrderAPI --> GetOrder[GetOrder Handler]
        OrderAPI --> CreateOrder[CreateOrder Handler]
        OrderAPI --> CancelOrder[CancelOrder Handler]
        
        GetOrder --> CacheCheck{Cache Check\nOrderCache.Get}
        CacheCheck -->|Cache Hit| ReturnOrder[Return Order]
        CacheCheck -->|Cache Miss| DBQuery[(PostgreSQL)]
        DBQuery --> CacheStore[Store in Redis\nTTL 5 min]
        CacheStore --> ReturnOrder
        
        CreateOrder --> ProcessPayment[Call Payment Service]
        ProcessPayment --> UpdateDB[(Update Order Status)]
        UpdateDB --> InvalidateCache[OrderCache.Delete\nInvalidate Cache]
        
        CancelOrder --> CheckStatus{Status == Paid?}
        CheckStatus -->|No| UpdateStatusDB[(Update to Cancelled)]
        UpdateStatusDB --> InvalidateCache2[OrderCache.Delete]
        CheckStatus -->|Yes| ReturnError[Return Error]
    end
    
    RedisCache[(Redis: Orders)] <--> OrderService
    
    PaymentService[Payment Service] -->|Publish event\npayment.completed| RabbitMQ[RabbitMQ Queue]
    
    subgraph NotificationService [Notification Service Worker]
        Consumer[RabbitMQ Consumer] -->|Consume message| ProcessMsg[Process Message]
        ProcessMsg --> IdempotencyCheck{Redis Check\nprocessed_payment:eventID}
        IdempotencyCheck -->|Already processed| AckMsg[Acknowledge Message]
        IdempotencyCheck -->|Not processed| SendEmail[EmailProvider.Send]
        SendEmail -->|Success| SetIdempotency[Redis Set\nTTL 24h]
        SetIdempotency --> AckMsg2[Acknowledge Message]
        SendEmail -->|Failure| RetryCheck{RetryCount < 3?}
        RetryCheck -->|Yes| Backoff[Exponential Backoff\n2s, 4s, 8s]
        Backoff --> Republish[Republish with incremented retry count]
        Republish --> AckOriginal[Acknowledge Original Message]
        RetryCheck -->|No| DLQ[Move to Dead Letter Queue]
        DLQ --> Nack[Nack without requeue]
    end
    
    RedisIdempotency[(Redis: Idempotency)] <--> NotificationService
    
    EmailProvider["Email Provider\nMock (80% failure)\nor Real Mailjet"] <--> SendEmail
    
    subgraph Legend [Legend]
        L1[Solid line: Synchronous call]
        L2[Dashed line: Asynchronous / Background]
        L3[(Database/Redis)]
    end
    ```