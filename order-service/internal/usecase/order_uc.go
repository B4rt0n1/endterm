package usecase

import (
	"context"
	"errors"
	"order-service/internal/domain"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidAmount             = errors.New("amount must be greater than 0")
	ErrCannotCancel              = errors.New("cannot cancel an order that is already paid")
	ErrPaymentServiceUnavailable = errors.New("payment service unavailable")
)

type OrderCache interface {
	Get(ctx context.Context, id string) (*domain.Order, error)
	Set(ctx context.Context, order *domain.Order, ttl time.Duration) error
	Delete(ctx context.Context, id string) error
}

type OrderUseCase struct {
	repo    OrderRepository
	payment PaymentGateway
	cache   OrderCache
}

func NewOrderUseCase(r OrderRepository, p PaymentGateway, c OrderCache) *OrderUseCase {
	return &OrderUseCase{repo: r, payment: p, cache: c}
}

func (uc *OrderUseCase) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	if cachedOrder, err := uc.cache.Get(ctx, id); err == nil && cachedOrder != nil {
		return cachedOrder, nil
	}
	order, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = uc.cache.Set(ctx, order, 5*time.Minute)
	return order, nil
}

func (uc *OrderUseCase) CreateOrder(ctx context.Context, customerID, itemName string, amount int64) (*domain.Order, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	order := &domain.Order{
		ID:         uuid.NewString(),
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     "Pending",
		CreatedAt:  time.Now(),
	}
	if err := uc.repo.Create(ctx, order); err != nil {
		return nil, err
	}
	status, err := uc.payment.ProcessPayment(ctx, order.ID, order.Amount)
	if err != nil {
		uc.updateAndInvalidate(ctx, order.ID, "Failed")
		return nil, ErrPaymentServiceUnavailable
	}
	newStatus := "Failed"
	if status == "Authorized" {
		newStatus = "Paid"
	}
	if err := uc.updateAndInvalidate(ctx, order.ID, newStatus); err != nil {
		return nil, err
	}
	order.Status = newStatus
	return order, nil
}

func (uc *OrderUseCase) updateAndInvalidate(ctx context.Context, id, status string) error {
	if err := uc.repo.UpdateStatus(ctx, id, status); err != nil {
		return err
	}
	return uc.cache.Delete(ctx, id)
}

func (uc *OrderUseCase) CancelOrder(ctx context.Context, id string) error {
	order, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if order.Status == "Paid" {
		return ErrCannotCancel
	}
	return uc.updateAndInvalidate(ctx, id, "Cancelled")
}
