package domain

import "time"

type Payment struct {
	ID            string
	BookingID     string
	Amount        float64
	Method        PaymentMethod
	TransactionID string
	Status        PaymentStatus
	PaidAt        time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (p *Payment) IsSuccessful() bool {
	return p.Status == PaymentStatusCompleted
}

func (p *Payment) IsRefundable() bool {
	return p.Status == PaymentStatusCompleted
}

func (p *Payment) IsFailed() bool {
	return p.Status == PaymentStatusFailed
}

func (p *Payment) IsPending() bool {
	return p.Status == PaymentStatusPending
}

func (p *Payment) IsRefunded() bool {
	return p.Status == PaymentStatusRefunded
}
