package repository

import (
	"context"
	"sync"
	"time"
	"trainPlatformSystem/domain"

	"github.com/google/uuid"
)

type PaymentRepository interface {
	CreatePayment(ctx context.Context, payment *domain.Payment) error
	GetPaymentByID(ctx context.Context, id string) (*domain.Payment, error)
	GetPaymentByBookingID(ctx context.Context, bookingID string) (*domain.Payment, error)
	UpdatePaymentStatus(ctx context.Context, id string, status domain.PaymentStatus) error
	UpdatePaymentTransaction(ctx context.Context, id, transactionID string) error
}

type paymentRepository struct {
	mu sync.RWMutex

	payments          map[string]*domain.Payment // paymentID -> payment
	paymentsByBooking map[string]*domain.Payment // bookingID -> payment
}

func NewPaymentRepository() PaymentRepository {
	return &paymentRepository{
		payments:          make(map[string]*domain.Payment),
		paymentsByBooking: make(map[string]*domain.Payment),
	}
}

func (r *paymentRepository) CreatePayment(ctx context.Context, payment *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	payment.ID = uuid.New().String()
	payment.Status = domain.PaymentStatusPending
	payment.CreatedAt = time.Now()
	payment.UpdatedAt = time.Now()

	r.payments[payment.ID] = payment
	r.paymentsByBooking[payment.BookingID] = payment

	return nil
}

func (r *paymentRepository) GetPaymentByID(ctx context.Context, id string) (*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	payment, exists := r.payments[id]
	if !exists {
		return nil, domain.ErrPaymentNotFound{PaymentID: id}
	}
	return payment, nil
}

func (r *paymentRepository) GetPaymentByBookingID(ctx context.Context, bookingID string) (*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	payment, exists := r.paymentsByBooking[bookingID]
	if !exists {
		return nil, domain.ErrPaymentNotFound{PaymentID: bookingID}
	}
	return payment, nil
}

func (r *paymentRepository) UpdatePaymentStatus(ctx context.Context, id string, status domain.PaymentStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	payment, exists := r.payments[id]
	if !exists {
		return domain.ErrPaymentNotFound{PaymentID: id}
	}

	payment.Status = status
	payment.UpdatedAt = time.Now()

	// Set PaidAt when payment is completed
	if status == domain.PaymentStatusCompleted {
		payment.PaidAt = time.Now()
	}

	return nil
}

func (r *paymentRepository) UpdatePaymentTransaction(ctx context.Context, id, transactionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	payment, exists := r.payments[id]
	if !exists {
		return domain.ErrPaymentNotFound{PaymentID: id}
	}

	payment.TransactionID = transactionID
	payment.UpdatedAt = time.Now()
	return nil
}
