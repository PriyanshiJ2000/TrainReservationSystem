package repository

import (
	"context"
	"math/rand"
	"sync"
	"time"
	"trainPlatformSystem/domain"

	"github.com/google/uuid"
)

type BookingRepository interface {
	// Booking operations
	CreateBooking(ctx context.Context, booking *domain.Booking) error
	GetBookingByID(ctx context.Context, id string) (*domain.Booking, error)
	GetBookingByPNR(ctx context.Context, pnr string) (*domain.Booking, error)
	GetBookingsByUserID(ctx context.Context, userID string) ([]*domain.Booking, error)
	GetBookingsByScheduleID(ctx context.Context, scheduleID string) ([]*domain.Booking, error)
	UpdateBookingStatus(ctx context.Context, id string, status domain.BookingStatus) error
	UpdateBookingAmount(ctx context.Context, id string, amount float64) error

	// Passenger operations
	CreatePassenger(ctx context.Context, passenger *domain.Passenger) error
	GetPassengerByID(ctx context.Context, id string) (*domain.Passenger, error)

	// Ticket operations
	CreateTicket(ctx context.Context, ticket *domain.Ticket) error
	GetTicketsByBookingID(ctx context.Context, bookingID string) ([]*domain.Ticket, error)
	GetTicketByID(ctx context.Context, id string) (*domain.Ticket, error)
	UpdateTicketStatus(ctx context.Context, ticketID string, status domain.BookingStatus) error
	UpdateTicketSeat(ctx context.Context, ticketID, seatID, coachID string) error
}

type bookingRepository struct {
	mu sync.RWMutex

	bookings           map[string]*domain.Booking   // bookingID -> booking
	bookingsByPNR      map[string]*domain.Booking   // PNR -> booking
	bookingsByUserID   map[string][]*domain.Booking // userID -> bookings
	bookingsBySchedule map[string][]*domain.Booking // scheduleID -> bookings

	passengers map[string]*domain.Passenger // passengerID -> passenger

	tickets          map[string]*domain.Ticket   // ticketID -> ticket
	ticketsByBooking map[string][]*domain.Ticket // bookingID -> tickets
}

func NewBookingRepository() BookingRepository {
	return &bookingRepository{
		bookings:           make(map[string]*domain.Booking),
		bookingsByPNR:      make(map[string]*domain.Booking),
		bookingsByUserID:   make(map[string][]*domain.Booking),
		bookingsBySchedule: make(map[string][]*domain.Booking),
		passengers:         make(map[string]*domain.Passenger),
		tickets:            make(map[string]*domain.Ticket),
		ticketsByBooking:   make(map[string][]*domain.Ticket),
	}
}

// generatePNR generates a 10-digit PNR number like IRCTC
func generatePNR() string {
	const digits = "0123456789"
	pnr := make([]byte, 10)
	for i := range pnr {
		pnr[i] = digits[rand.Intn(len(digits))]
	}
	return string(pnr)
}

// ==================== Booking Operations ====================

func (r *bookingRepository) CreateBooking(ctx context.Context, booking *domain.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	booking.ID = uuid.New().String()
	booking.PNRNumber = generatePNR()
	booking.Status = domain.BookingStatusPending
	booking.BookedAt = time.Now()
	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	// Ensure PNR is unique (regenerate if collision)
	for {
		if _, exists := r.bookingsByPNR[booking.PNRNumber]; !exists {
			break
		}
		booking.PNRNumber = generatePNR()
	}

	r.bookings[booking.ID] = booking
	r.bookingsByPNR[booking.PNRNumber] = booking
	r.bookingsByUserID[booking.UserID] = append(r.bookingsByUserID[booking.UserID], booking)
	r.bookingsBySchedule[booking.TrainScheduleID] = append(r.bookingsBySchedule[booking.TrainScheduleID], booking)

	return nil
}

func (r *bookingRepository) GetBookingByID(ctx context.Context, id string) (*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	booking, exists := r.bookings[id]
	if !exists {
		return nil, domain.ErrBookingNotFound{BookingID: id}
	}
	return booking, nil
}

func (r *bookingRepository) GetBookingByPNR(ctx context.Context, pnr string) (*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	booking, exists := r.bookingsByPNR[pnr]
	if !exists {
		return nil, domain.ErrBookingNotFound{BookingID: pnr}
	}
	return booking, nil
}

func (r *bookingRepository) GetBookingsByUserID(ctx context.Context, userID string) ([]*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	bookings, exists := r.bookingsByUserID[userID]
	if !exists || len(bookings) == 0 {
		return []*domain.Booking{}, nil
	}
	return bookings, nil
}

func (r *bookingRepository) GetBookingsByScheduleID(ctx context.Context, scheduleID string) ([]*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	bookings, exists := r.bookingsBySchedule[scheduleID]
	if !exists || len(bookings) == 0 {
		return []*domain.Booking{}, nil
	}
	return bookings, nil
}

func (r *bookingRepository) UpdateBookingStatus(ctx context.Context, id string, status domain.BookingStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	booking, exists := r.bookings[id]
	if !exists {
		return domain.ErrBookingNotFound{BookingID: id}
	}

	// Validate status transition
	if booking.Status == domain.BookingStatusCancelled {
		return domain.ErrBookingAlreadyCancelled{BookingID: id}
	}

	booking.Status = status
	booking.UpdatedAt = time.Now()
	return nil
}

func (r *bookingRepository) UpdateBookingAmount(ctx context.Context, id string, amount float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	booking, exists := r.bookings[id]
	if !exists {
		return domain.ErrBookingNotFound{BookingID: id}
	}

	booking.TotalAmount = amount
	booking.UpdatedAt = time.Now()
	return nil
}

// ==================== Passenger Operations ====================

func (r *bookingRepository) CreatePassenger(ctx context.Context, passenger *domain.Passenger) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	passenger.ID = uuid.New().String()
	r.passengers[passenger.ID] = passenger
	return nil
}

func (r *bookingRepository) GetPassengerByID(ctx context.Context, id string) (*domain.Passenger, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	passenger, exists := r.passengers[id]
	if !exists {
		return nil, domain.ErrValidation{Field: "passengerID", Message: "passenger not found"}
	}
	return passenger, nil
}

// ==================== Ticket Operations ====================

func (r *bookingRepository) CreateTicket(ctx context.Context, ticket *domain.Ticket) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Verify booking exists
	_, exists := r.bookings[ticket.BookingID]
	if !exists {
		return domain.ErrBookingNotFound{BookingID: ticket.BookingID}
	}

	ticket.ID = uuid.New().String()
	ticket.Status = domain.BookingStatusPending
	ticket.CreatedAt = time.Now()

	r.tickets[ticket.ID] = ticket
	r.ticketsByBooking[ticket.BookingID] = append(r.ticketsByBooking[ticket.BookingID], ticket)

	return nil
}

func (r *bookingRepository) GetTicketsByBookingID(ctx context.Context, bookingID string) ([]*domain.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tickets, exists := r.ticketsByBooking[bookingID]
	if !exists || len(tickets) == 0 {
		return []*domain.Ticket{}, nil
	}
	return tickets, nil
}

func (r *bookingRepository) GetTicketByID(ctx context.Context, id string) (*domain.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ticket, exists := r.tickets[id]
	if !exists {
		return nil, domain.ErrTicketNotFound{TicketID: id}
	}
	return ticket, nil
}

func (r *bookingRepository) UpdateTicketStatus(ctx context.Context, ticketID string, status domain.BookingStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	ticket, exists := r.tickets[ticketID]
	if !exists {
		return domain.ErrTicketNotFound{TicketID: ticketID}
	}

	ticket.Status = status
	return nil
}

func (r *bookingRepository) UpdateTicketSeat(ctx context.Context, ticketID, seatID, coachID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	ticket, exists := r.tickets[ticketID]
	if !exists {
		return domain.ErrTicketNotFound{TicketID: ticketID}
	}

	ticket.SeatID = seatID
	ticket.CoachID = coachID
	return nil
}
