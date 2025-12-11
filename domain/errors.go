package domain

import "fmt"

// Station errors

type ErrStationNotFound struct {
	StationID string
}

func (e ErrStationNotFound) Error() string {
	return fmt.Sprintf("station not found: %s", e.StationID)
}

type ErrStationAlreadyExists struct {
	StationCode string
}

func (e ErrStationAlreadyExists) Error() string {
	return fmt.Sprintf("station already exists with code: %s", e.StationCode)
}

// Train errors

type ErrTrainNotFound struct {
	TrainID     string
	TrainNumber string
}

func (e ErrTrainNotFound) Error() string {
	if e.TrainNumber != "" {
		return fmt.Sprintf("train not found with number: %s", e.TrainNumber)
	}
	return fmt.Sprintf("train not found with ID: %s", e.TrainID)
}

type ErrTrainAlreadyExists struct {
	TrainNumber string
}

func (e ErrTrainAlreadyExists) Error() string {
	return fmt.Sprintf("train already exists with number: %s", e.TrainNumber)
}

// Schedule errors

type ErrScheduleNotFound struct {
	ScheduleID string
}

func (e ErrScheduleNotFound) Error() string {
	return fmt.Sprintf("schedule not found: %s", e.ScheduleID)
}

type ErrInvalidRoute struct {
	SourceStationID string
	DestStationID   string
	Reason          string
}

func (e ErrInvalidRoute) Error() string {
	return fmt.Sprintf("invalid route from %s to %s: %s", e.SourceStationID, e.DestStationID, e.Reason)
}

// Booking errors

type ErrBookingNotFound struct {
	BookingID string
}

func (e ErrBookingNotFound) Error() string {
	return fmt.Sprintf("booking not found: %s", e.BookingID)
}

type ErrNoSeatsAvailable struct {
	TrainScheduleID string
	Class           TrainClass
}

func (e ErrNoSeatsAvailable) Error() string {
	return fmt.Sprintf("no seats available for schedule %s in class %s", e.TrainScheduleID, e.Class)
}

type ErrBookingAlreadyCancelled struct {
	BookingID string
}

func (e ErrBookingAlreadyCancelled) Error() string {
	return fmt.Sprintf("booking already cancelled: %s", e.BookingID)
}

// Payment errors

type ErrPaymentNotFound struct {
	PaymentID string
}

func (e ErrPaymentNotFound) Error() string {
	return fmt.Sprintf("payment not found: %s", e.PaymentID)
}

type ErrPaymentFailed struct {
	BookingID string
	Reason    string
}

func (e ErrPaymentFailed) Error() string {
	return fmt.Sprintf("payment failed for booking %s: %s", e.BookingID, e.Reason)
}

type ErrInvalidPaymentStatus struct {
	CurrentStatus  PaymentStatus
	ExpectedStatus PaymentStatus
}

func (e ErrInvalidPaymentStatus) Error() string {
	return fmt.Sprintf("invalid payment status: expected %s, got %s", e.ExpectedStatus, e.CurrentStatus)
}

// Platform errors

type ErrPlatformNotFound struct {
	PlatformID string
}

func (e ErrPlatformNotFound) Error() string {
	return fmt.Sprintf("platform not found: %s", e.PlatformID)
}

type ErrPlatformNotAvailable struct {
	StationID  string
	PlatformID string
}

func (e ErrPlatformNotAvailable) Error() string {
	return fmt.Sprintf("platform %s not available at station %s", e.PlatformID, e.StationID)
}

// Coach and Seat errors

type ErrCoachNotFound struct {
	CoachID string
}

func (e ErrCoachNotFound) Error() string {
	return fmt.Sprintf("coach not found: %s", e.CoachID)
}

type ErrSeatNotFound struct {
	SeatID string
}

func (e ErrSeatNotFound) Error() string {
	return fmt.Sprintf("seat not found: %s", e.SeatID)
}

type ErrSeatAlreadyBooked struct {
	SeatID  string
	CoachID string
}

func (e ErrSeatAlreadyBooked) Error() string {
	return fmt.Sprintf("seat %s in coach %s is already booked", e.SeatID, e.CoachID)
}

// Ticket errors

type ErrTicketNotFound struct {
	TicketID string
}

func (e ErrTicketNotFound) Error() string {
	return fmt.Sprintf("ticket not found: %s", e.TicketID)
}

// Generic validation error

type ErrValidation struct {
	Field   string
	Message string
}

func (e ErrValidation) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// Unauthorized error

type ErrUnauthorized struct {
	UserID string
	Action string
}

func (e ErrUnauthorized) Error() string {
	return fmt.Sprintf("user %s is not authorized to %s", e.UserID, e.Action)
}

type ErrCoachFull struct {
	CoachID string
}

func (e ErrCoachFull) Error() string {
	return fmt.Sprintf("coach %s is full", e.CoachID)
}

type ErrSeatFull struct {
	SeatID string
}

func (e ErrSeatFull) Error() string {
	return fmt.Sprintf("seat %s is full", e.SeatID)
}

type ErrClassConfigAlreadyExists struct {
	TrainID string
	Class   TrainClass
}

func (e ErrClassConfigAlreadyExists) Error() string {
	return fmt.Sprintf("class config already exists for train %s in class %s", e.TrainID, e.Class)
}

type ErrClassConfigNotFound struct {
	TrainID string
	Class   TrainClass
}

func (e ErrClassConfigNotFound) Error() string {
	return fmt.Sprintf("class config not found for train %s in class %s", e.TrainID, e.Class)
}

type ErrTrainFull struct {
	TrainID     string
	TrainNumber string
}

func (e ErrTrainFull) Error() string {
	return fmt.Sprintf("train %s (number: %s) is full", e.TrainID, e.TrainNumber)
}
