package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notification-service/internal/adapter"
	"notification-service/internal/domain"
	"notification-service/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/go-redis/redis/v8"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	defaultQueueName = "payment.completed"
	maxRetryAttempts = 5
	idempotencyTTL   = 24 * time.Hour
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rabbitURL := os.Getenv("RABBITMQ_URL")
	redisURL := os.Getenv("REDIS_URL")
	if rabbitURL == "" || redisURL == "" {
		log.Fatal("RABBITMQ_URL and REDIS_URL must be set")
	}

	router := gin.Default()
	router.Use(middleware.PrometheusMiddleware("notification-service"))
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	go func() {
		log.Println("Metrics server listening on :2113")
		if err := router.Run(":2113"); err != nil {
			log.Fatalf("Failed to start metrics server: %v", err)
		}
	}()

	rdb := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis connection failed: %v", err)
	}

	rabbitAdapter, err := adapter.NewRabbitMQAdapter(rabbitURL, defaultQueueName, maxRetryAttempts)
	if err != nil {
		log.Fatalf("Failed to create RabbitMQ adapter: %v", err)
	}
	defer rabbitAdapter.Close()

	var emailProvider adapter.EmailSender
	if os.Getenv("PROVIDER_MODE") == "REAL" {
		emailProvider = adapter.NewMailjetAdapter()
		log.Println("Using REAL email provider (Mailjet)")
	} else {
		emailProvider = adapter.NewMockEmailAdapter()
		log.Println("Using SIMULATED email provider (mock with random failures)")
	}

	msgs, err := rabbitAdapter.Consume()
	if err != nil {
		log.Fatalf("Failed to start consumer: %v", err)
	}

	go func() {
		log.Println("Notification worker started, waiting for messages...")
		for d := range msgs {
			go func(delivery amqp.Delivery) {
				processMessage(ctx, rdb, rabbitAdapter, emailProvider, delivery)
			}(d)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down gracefully...")
	cancel()
	time.Sleep(5 * time.Second)
	log.Println("Worker stopped")
}

func processMessage(ctx context.Context, rdb *redis.Client, rabbitAdapter *adapter.RabbitMQAdapter,
	emailProvider adapter.EmailSender, delivery amqp.Delivery) {

	var event domain.PaymentCompletedEvent
	if err := json.Unmarshal(delivery.Body, &event); err != nil {
		log.Printf("Invalid message body: %v. Nacking without retry.", err)
		delivery.Nack(false, false)
		return
	}

	cacheKey := "processed_payment:" + event.EventID
	exists, err := rdb.Exists(ctx, cacheKey).Result()
	if err != nil {
		log.Printf("Redis Exists error for %s: %v. Assuming not processed.", cacheKey, err)
	}
	if exists > 0 {
		log.Printf("Payment %s already processed. Skipping.", event.EventID)
		delivery.Ack(false)
		return
	}

	err = emailProvider.Send(ctx, event.CustomerEmail, "Payment Confirmed", "Your order is ready!")

	if err != nil {
		retryCount := rabbitAdapter.RetryCount(delivery.Headers)
		if retryCount < maxRetryAttempts {
			backoffSec := 1 << (retryCount + 1) // 2,4,8,16,32
			log.Printf("Send failed for Order %s (attempt %d/%d). Retrying in %d seconds.",
				event.OrderID, retryCount+1, maxRetryAttempts, backoffSec)

			select {
			case <-time.After(time.Duration(backoffSec) * time.Second):
			case <-ctx.Done():
				log.Printf("Shutdown detected, not retrying Order %s", event.OrderID)
				delivery.Nack(false, false)
				return
			}

			if err := rabbitAdapter.RepublishForRetry(delivery); err != nil {
				log.Printf("Failed to republish Order %s for retry: %v. Nacking.", event.OrderID, err)
				delivery.Nack(false, false)
				return
			}
			delivery.Ack(false)
			return
		} else {
			log.Printf("Max retries reached for Order %s. Moving to DLQ.", event.OrderID)
			delivery.Nack(false, false)
			return
		}
	}

	if err := rdb.Set(ctx, cacheKey, "completed", idempotencyTTL).Err(); err != nil {
		log.Printf("Warning: failed to set idempotency key for %s: %v", event.EventID, err)
	}
	delivery.Ack(false)
	log.Printf("Successfully sent notification for Order %s, Payment %s", event.OrderID, event.EventID)
}
