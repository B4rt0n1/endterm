package usecase

import "notification-service/internal/domain"

type NotificationUseCase struct {
	deduper *domain.Deduper
}

func NewNotificationUseCase(deduper *domain.Deduper) *NotificationUseCase {
	return &NotificationUseCase{deduper: deduper}
}

func (u *NotificationUseCase) Notify(event *domain.PaymentCompletedEvent) (duplicate bool, err error) {
	if err := event.Validate(); err != nil {
		return false, err
	}

	if !u.deduper.Add(event.EventID) {
		return true, nil
	}

	return false, nil
}
