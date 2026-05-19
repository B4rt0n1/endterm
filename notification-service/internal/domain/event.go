package domain

import "errors"

type PaymentCompletedEvent struct {
	EventID       string `json:"event_id"`
	OrderID       string `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
}

func (e *PaymentCompletedEvent) Validate() error {
	if e.EventID == "" {
		return errors.New("missing event id")
	}
	if e.OrderID == "" {
		return errors.New("missing order id")
	}
	if e.CustomerEmail == "" {
		return errors.New("missing customer email")
	}
	return nil
}
