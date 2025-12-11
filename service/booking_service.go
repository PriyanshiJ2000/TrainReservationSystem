package service

import (
	"context"
	"sync"
	"time"
	"trainPlatformSystem/domain"
	"trainPlatformSystem/repository"
	"trainPlatformSystem/strategy"
)

// CreateBookingRequest contains all info needed to create a booking
type CreateBookingRequest struct {
	UserID               string
	TrainScheduleID      string
	SourceStationID      string
	DestinationStationID string
	Class                domain.TrainClass
	Passengers           []*domain.Passenger
}

// BookingResponse contains booking details with tickets
type BookingResponse struct {
	Booking    *domain.Booking
	Tickets    []*domain.Ticket
	Passengers []*domain.Passenger
	Payment    *domain.Payment

	// Computed fields
	SourceStation      *domain.Station
	DestinationStation *domain.Station
	FareBreakdown      *strategy.FareResponse
}

// BookingService handles the complete booking flow
type BookingService interface {
	// Search trains from source to destination on a date
	SearchTrains(ctx context.Context, sourceStationID, destStationID string, date time.Time) ([]*repository.TrainSearchResult, error)

	// Booking flow
	CreateBooking(ctx context.Context, request *CreateBookingRequest) (*BookingResponse, error)
	ProcessPayment(ctx context.Context, bookingID string, paymentDetails *strategy.PaymentDetails) error
	ConfirmBooking(ctx context.Context, bookingID string) error
	CancelBooking(ctx context.Context, bookingID string) error

	// Queries
	GetBookingByID(ctx context.Context, bookingID string) (*BookingResponse, error)
	GetBookingByPNR(ctx context.Context, pnr string) (*BookingResponse, error)
	GetBookingsByUser(ctx context.Context, userID string) ([]*BookingResponse, error)
}

type bookingService struct {
	mu sync.Mutex // For seat allocation

	stationRepo  repository.StationRepository
	trainRepo    repository.TrainRepository
	scheduleRepo repository.ScheduleRepository
	bookingRepo  repository.BookingRepository
	paymentRepo  repository.PaymentRepository

	pricingStrategy strategy.PricingStrategy
}

func NewBookingService(
	stationRepo repository.StationRepository,
	trainRepo repository.TrainRepository,
	scheduleRepo repository.ScheduleRepository,
	bookingRepo repository.BookingRepository,
	paymentRepo repository.PaymentRepository,
	pricingStrategy strategy.PricingStrategy,
) BookingService {
	return &bookingService{
		stationRepo:     stationRepo,
		trainRepo:       trainRepo,
		scheduleRepo:    scheduleRepo,
		bookingRepo:     bookingRepo,
		paymentRepo:     paymentRepo,
		pricingStrategy: pricingStrategy,
	}
}

// ==================== Search ====================

func (s *bookingService) SearchTrains(ctx context.Context, sourceStationID, destStationID string, date time.Time) ([]*repository.TrainSearchResult, error) {
	// Validate stations exist
	_, err := s.stationRepo.GetStationByID(ctx, sourceStationID)
	if err != nil {
		return nil, err
	}
	_, err = s.stationRepo.GetStationByID(ctx, destStationID)
	if err != nil {
		return nil, err
	}

	// Search trains
	return s.scheduleRepo.SearchTrains(ctx, sourceStationID, destStationID, date)
}

// ==================== Booking Flow ====================

func (s *bookingService) CreateBooking(ctx context.Context, request *CreateBookingRequest) (*BookingResponse, error) {
	// Validate request
	if err := s.validateBookingRequest(ctx, request); err != nil {
		return nil, err
	}

	// Get schedule and stops for pricing
	schedule, err := s.scheduleRepo.GetScheduleByID(ctx, request.TrainScheduleID)
	if err != nil {
		return nil, err
	}

	sourceStop, err := s.scheduleRepo.GetStopByStationAndSchedule(ctx, request.TrainScheduleID, request.SourceStationID)
	if err != nil {
		return nil, err
	}

	destStop, err := s.scheduleRepo.GetStopByStationAndSchedule(ctx, request.TrainScheduleID, request.DestinationStationID)
	if err != nil {
		return nil, err
	}

	// Validate route direction
	if sourceStop.StopOrder >= destStop.StopOrder {
		return nil, domain.ErrInvalidRoute{
			SourceStationID: request.SourceStationID,
			DestStationID:   request.DestinationStationID,
			Reason:          "source station must come before destination in route",
		}
	}

	// Get class config for pricing
	classConfig, err := s.trainRepo.GetClassConfig(ctx, schedule.TrainID, request.Class)
	if err != nil {
		// Use default config if not set
		classConfig = &domain.ClassConfig{
			TrainID:        schedule.TrainID,
			Class:          request.Class,
			BasePricePerKM: 1.0,
			AvailableSeats: 100,
		}
	}

	// Calculate fare
	searchResult := &repository.TrainSearchResult{
		Schedule:        schedule,
		SourceStop:      sourceStop,
		DestinationStop: destStop,
		DistanceKM:      destStop.DistanceFromOriginKM - sourceStop.DistanceFromOriginKM,
	}

	fareResponse := s.pricingStrategy.CalculateFare(&strategy.FareRequest{
		SearchResult: searchResult,
		ClassConfig:  classConfig,
		Passengers:   len(request.Passengers),
	})

	// Allocate seats (with lock for concurrency)
	s.mu.Lock()
	seats, err := s.allocateSeats(ctx, schedule.TrainID, request.Class, len(request.Passengers))
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}

	// Create booking
	booking := &domain.Booking{
		UserID:               request.UserID,
		TrainScheduleID:      request.TrainScheduleID,
		SourceStationID:      request.SourceStationID,
		DestinationStationID: request.DestinationStationID,
		Class:                request.Class,
		TotalPassengers:      len(request.Passengers),
		TotalAmount:          fareResponse.TotalFare,
		Status:               domain.BookingStatusPending,
	}

	if err := s.bookingRepo.CreateBooking(ctx, booking); err != nil {
		// Rollback seat allocation
		s.rollbackSeats(ctx, seats)
		return nil, err
	}

	// Create passengers and tickets
	var tickets []*domain.Ticket
	var passengers []*domain.Passenger

	for i, passenger := range request.Passengers {
		// Create passenger
		if err := s.bookingRepo.CreatePassenger(ctx, passenger); err != nil {
			s.rollbackBooking(ctx, booking.ID, seats)
			return nil, err
		}
		passengers = append(passengers, passenger)

		// Create ticket
		ticket := &domain.Ticket{
			BookingID:       booking.ID,
			PassengerID:     passenger.ID,
			TrainScheduleID: request.TrainScheduleID,
			Status:          domain.BookingStatusPending,
		}

		// Assign seat if available
		if i < len(seats) {
			ticket.SeatID = seats[i].ID
			ticket.CoachID = seats[i].CoachID
		}

		if err := s.bookingRepo.CreateTicket(ctx, ticket); err != nil {
			s.rollbackBooking(ctx, booking.ID, seats)
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	// Create pending payment
	payment := &domain.Payment{
		BookingID: booking.ID,
		Amount:    fareResponse.TotalFare,
		Status:    domain.PaymentStatusPending,
	}
	if err := s.paymentRepo.CreatePayment(ctx, payment); err != nil {
		s.rollbackBooking(ctx, booking.ID, seats)
		return nil, err
	}

	// Get station details for response
	sourceStation, _ := s.stationRepo.GetStationByID(ctx, request.SourceStationID)
	destStation, _ := s.stationRepo.GetStationByID(ctx, request.DestinationStationID)

	return &BookingResponse{
		Booking:            booking,
		Tickets:            tickets,
		Passengers:         passengers,
		Payment:            payment,
		SourceStation:      sourceStation,
		DestinationStation: destStation,
		FareBreakdown:      fareResponse,
	}, nil
}

func (s *bookingService) ProcessPayment(ctx context.Context, bookingID string, paymentDetails *strategy.PaymentDetails) error {
	// Get booking
	booking, err := s.bookingRepo.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}

	if booking.Status != domain.BookingStatusPending {
		return domain.ErrValidation{Field: "booking_status", Message: "booking is not in pending state"}
	}

	// Get payment
	payment, err := s.paymentRepo.GetPaymentByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}

	// Get payment strategy
	paymentStrategy, err := strategy.GetPaymentStrategy(paymentDetails.Method)
	if err != nil {
		return err
	}

	// Process payment
	paymentDetails.Amount = payment.Amount
	paymentDetails.BookingID = bookingID

	result, err := paymentStrategy.ProcessPayment(paymentDetails)
	if err != nil {
		return err
	}

	// Update payment record
	if err := s.paymentRepo.UpdatePaymentTransaction(ctx, payment.ID, result.TransactionID); err != nil {
		return err
	}

	if result.Success {
		// Payment successful
		if err := s.paymentRepo.UpdatePaymentStatus(ctx, payment.ID, domain.PaymentStatusCompleted); err != nil {
			return err
		}
		// Auto-confirm booking on successful payment
		return s.ConfirmBooking(ctx, bookingID)
	} else {
		// Payment failed
		if err := s.paymentRepo.UpdatePaymentStatus(ctx, payment.ID, domain.PaymentStatusFailed); err != nil {
			return err
		}
		return domain.ErrPaymentFailed{BookingID: bookingID, Reason: result.Message}
	}
}

func (s *bookingService) ConfirmBooking(ctx context.Context, bookingID string) error {
	// Update booking status
	if err := s.bookingRepo.UpdateBookingStatus(ctx, bookingID, domain.BookingStatusConfirmed); err != nil {
		return err
	}

	// Update all tickets to confirmed
	tickets, err := s.bookingRepo.GetTicketsByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}

	for _, ticket := range tickets {
		if err := s.bookingRepo.UpdateTicketStatus(ctx, ticket.ID, domain.BookingStatusConfirmed); err != nil {
			return err
		}
		// Mark seats as booked
		if ticket.SeatID != "" {
			if err := s.trainRepo.UpdateSeatStatus(ctx, ticket.SeatID, domain.SeatStatusOccupied); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *bookingService) CancelBooking(ctx context.Context, bookingID string) error {
	booking, err := s.bookingRepo.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}

	if !booking.IsCancellable() {
		return domain.ErrBookingAlreadyCancelled{BookingID: bookingID}
	}

	// Get tickets and release seats
	tickets, err := s.bookingRepo.GetTicketsByBookingID(ctx, bookingID)
	if err != nil {
		return err
	}

	for _, ticket := range tickets {
		// Release seat
		if ticket.SeatID != "" {
			if err := s.trainRepo.UpdateSeatStatus(ctx, ticket.SeatID, domain.SeatStatusAvailable); err != nil {
				return err
			}
		}
		// Cancel ticket
		if err := s.bookingRepo.UpdateTicketStatus(ctx, ticket.ID, domain.BookingStatusCancelled); err != nil {
			return err
		}
	}

	// Cancel booking
	if err := s.bookingRepo.UpdateBookingStatus(ctx, bookingID, domain.BookingStatusCancelled); err != nil {
		return err
	}

	// Process refund if payment was completed
	payment, err := s.paymentRepo.GetPaymentByBookingID(ctx, bookingID)
	if err == nil && payment.IsSuccessful() {
		paymentStrategy, _ := strategy.GetPaymentStrategy(payment.Method)
		if paymentStrategy != nil {
			_, _ = paymentStrategy.RefundPayment(payment.TransactionID, payment.Amount)
		}
		_ = s.paymentRepo.UpdatePaymentStatus(ctx, payment.ID, domain.PaymentStatusRefunded)
	}

	return nil
}

// ==================== Queries ====================

func (s *bookingService) GetBookingByID(ctx context.Context, bookingID string) (*BookingResponse, error) {
	booking, err := s.bookingRepo.GetBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	return s.buildBookingResponse(ctx, booking)
}

func (s *bookingService) GetBookingByPNR(ctx context.Context, pnr string) (*BookingResponse, error) {
	booking, err := s.bookingRepo.GetBookingByPNR(ctx, pnr)
	if err != nil {
		return nil, err
	}
	return s.buildBookingResponse(ctx, booking)
}

func (s *bookingService) GetBookingsByUser(ctx context.Context, userID string) ([]*BookingResponse, error) {
	bookings, err := s.bookingRepo.GetBookingsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var responses []*BookingResponse
	for _, booking := range bookings {
		response, err := s.buildBookingResponse(ctx, booking)
		if err != nil {
			continue // Skip failed ones
		}
		responses = append(responses, response)
	}
	return responses, nil
}

// ==================== Helper Methods ====================

func (s *bookingService) validateBookingRequest(ctx context.Context, request *CreateBookingRequest) error {
	if request.UserID == "" {
		return domain.ErrValidation{Field: "user_id", Message: "user ID is required"}
	}
	if request.TrainScheduleID == "" {
		return domain.ErrValidation{Field: "train_schedule_id", Message: "train schedule ID is required"}
	}
	if request.SourceStationID == "" {
		return domain.ErrValidation{Field: "source_station_id", Message: "source station is required"}
	}
	if request.DestinationStationID == "" {
		return domain.ErrValidation{Field: "destination_station_id", Message: "destination station is required"}
	}
	if request.SourceStationID == request.DestinationStationID {
		return domain.ErrValidation{Field: "stations", Message: "source and destination cannot be same"}
	}
	if !request.Class.Validate() {
		return domain.ErrValidation{Field: "class", Message: "invalid train class"}
	}
	if len(request.Passengers) == 0 {
		return domain.ErrValidation{Field: "passengers", Message: "at least one passenger is required"}
	}
	if len(request.Passengers) > 6 {
		return domain.ErrValidation{Field: "passengers", Message: "maximum 6 passengers allowed per booking"}
	}

	// Validate schedule exists and is active
	schedule, err := s.scheduleRepo.GetScheduleByID(ctx, request.TrainScheduleID)
	if err != nil {
		return err
	}
	if schedule.Status != domain.TrainScheduleStatusActive {
		return domain.ErrValidation{Field: "schedule", Message: "train schedule is not active"}
	}

	return nil
}

func (s *bookingService) allocateSeats(ctx context.Context, trainID string, class domain.TrainClass, count int) ([]*domain.Seat, error) {
	// Get coaches for this train of the required class
	coaches, err := s.trainRepo.GetCoachByTrainID(ctx, trainID)
	if err != nil {
		return nil, err
	}

	var allocatedSeats []*domain.Seat

	for _, coach := range coaches {
		if coach.Class != class {
			continue
		}

		// Get seats for this coach
		seats, err := s.trainRepo.GetSeatByCoachID(ctx, coach.ID)
		if err != nil {
			continue
		}

		for _, seat := range seats {
			if seat.Status == domain.SeatStatusAvailable {
				// Mark seat as reserved (temporary hold)
				if err := s.trainRepo.UpdateSeatStatus(ctx, seat.ID, domain.SeatStatusReserved); err != nil {
					continue
				}
				allocatedSeats = append(allocatedSeats, seat)

				if len(allocatedSeats) >= count {
					return allocatedSeats, nil
				}
			}
		}
	}

	// If we couldn't allocate enough seats, put booking on waiting list
	// For now, return what we have (partial allocation) or empty
	if len(allocatedSeats) == 0 {
		return nil, domain.ErrNoSeatsAvailable{TrainScheduleID: trainID, Class: class}
	}

	return allocatedSeats, nil
}

func (s *bookingService) rollbackSeats(ctx context.Context, seats []*domain.Seat) {
	for _, seat := range seats {
		_ = s.trainRepo.UpdateSeatStatus(ctx, seat.ID, domain.SeatStatusAvailable)
	}
}

func (s *bookingService) rollbackBooking(ctx context.Context, bookingID string, seats []*domain.Seat) {
	s.rollbackSeats(ctx, seats)
	_ = s.bookingRepo.UpdateBookingStatus(ctx, bookingID, domain.BookingStatusCancelled)
}

func (s *bookingService) buildBookingResponse(ctx context.Context, booking *domain.Booking) (*BookingResponse, error) {
	tickets, _ := s.bookingRepo.GetTicketsByBookingID(ctx, booking.ID)
	payment, _ := s.paymentRepo.GetPaymentByBookingID(ctx, booking.ID)
	sourceStation, _ := s.stationRepo.GetStationByID(ctx, booking.SourceStationID)
	destStation, _ := s.stationRepo.GetStationByID(ctx, booking.DestinationStationID)

	var passengers []*domain.Passenger
	for _, ticket := range tickets {
		passenger, err := s.bookingRepo.GetPassengerByID(ctx, ticket.PassengerID)
		if err == nil {
			passengers = append(passengers, passenger)
		}
	}

	return &BookingResponse{
		Booking:            booking,
		Tickets:            tickets,
		Passengers:         passengers,
		Payment:            payment,
		SourceStation:      sourceStation,
		DestinationStation: destStation,
	}, nil
}
