package adapter

import (
	"context"
	"log"
	"math/rand"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	deadLetterExchangeName = "payment.completed.dlx"
	deadLetterQueueName    = "payment.completed.dlq"
)

type RabbitMQAdapter struct {
	conn             *amqp.Connection
	ch               *amqp.Channel
	queueName        string
	maxRetryAttempts int
}

type EmailSender interface {
	Send(ctx context.Context, to, subject, body string) error
}

type MailjetAdapter struct{}

func NewMailjetAdapter() *MailjetAdapter {
	return &MailjetAdapter{}
}

func (m *MailjetAdapter) Send(ctx context.Context, to, subject, body string) error {
	log.Printf("[MAILJET] Sending email to %s: %s - %s", to, subject, body)

	time.Sleep(100 * time.Millisecond)
	return nil
}

type MockEmailAdapter struct{}

func NewMockEmailAdapter() *MockEmailAdapter {
	return &MockEmailAdapter{}
}

func (m *MockEmailAdapter) Send(ctx context.Context, to, subject, body string) error {
	time.Sleep(200 * time.Millisecond)

	if rand.Float64() < 0.8 {
		log.Printf("[MOCK] Random failure for email to %s", to)
		return context.DeadlineExceeded
	}
	log.Printf("[MOCK] Email sent to %s: %s - %s", to, subject, body)
	return nil
}

func NewRabbitMQAdapter(url, queueName string, maxRetryAttempts int) (*RabbitMQAdapter, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	a := &RabbitMQAdapter{
		conn:             conn,
		ch:               ch,
		queueName:        queueName,
		maxRetryAttempts: maxRetryAttempts,
	}

	if err := a.setup(); err != nil {
		a.Close()
		return nil, err
	}

	return a, nil
}

func (a *RabbitMQAdapter) setup() error {
	if err := a.ch.ExchangeDeclare(deadLetterExchangeName, "direct", true, false, false, false, nil); err != nil {
		return err
	}

	if _, err := a.ch.QueueDeclare(deadLetterQueueName, true, false, false, false, nil); err != nil {
		return err
	}

	if err := a.ch.QueueBind(deadLetterQueueName, deadLetterQueueName, deadLetterExchangeName, false, nil); err != nil {
		return err
	}

	queueArgs := amqp.Table{
		"x-dead-letter-exchange":    deadLetterExchangeName,
		"x-dead-letter-routing-key": deadLetterQueueName,
	}

	if _, err := a.ch.QueueDeclare(a.queueName, true, false, false, false, queueArgs); err != nil {
		return err
	}

	return nil
}

func (a *RabbitMQAdapter) Close() {
	if a.ch != nil {
		a.ch.Close()
	}
	if a.conn != nil {
		a.conn.Close()
	}
}

func (a *RabbitMQAdapter) Consume() (<-chan amqp.Delivery, error) {
	return a.ch.Consume(
		a.queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
}

func (a *RabbitMQAdapter) RetryCount(headers amqp.Table) int {
	if headers == nil {
		return 0
	}

	switch v := headers["x-retry-count"].(type) {
	case int:
		return v
	case int8:
		return int(v)
	case int16:
		return int(v)
	case int32:
		return int(v)
	case int64:
		return int(v)
	case uint8:
		return int(v)
	case uint16:
		return int(v)
	case uint32:
		return int(v)
	case uint64:
		return int(v)
	case float32:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

func (a *RabbitMQAdapter) RepublishForRetry(d amqp.Delivery) error {
	headers := d.Headers
	if headers == nil {
		headers = amqp.Table{}
	}

	headers["x-retry-count"] = a.RetryCount(headers) + 1

	return a.ch.Publish(
		"",
		a.queueName,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Headers:      headers,
			Body:         d.Body,
		},
	)
}
