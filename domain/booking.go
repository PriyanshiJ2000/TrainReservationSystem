package domain

import (
	"fmt"
	"time"
)

type Passenger struct {
	ID       string
	Name     string
	Age      int
	Gender   string
	IDType   string
	IDNumber string
}

type Ticket struct {
	ID              string
	BookingID       string
	PassengerID     string
	TrainScheduleID string
	SeatID          string
	CoachID         string
	Status          BookingStatus
	CreatedAt       time.Time
}

type Booking struct {
	ID                   string
	PNRNumber            string
	UserID               string
	TrainScheduleID      string
	SourceStationID      string
	DestinationStationID string
	Class                TrainClass
	TotalPassengers      int
	TotalAmount          float64
	Status               BookingStatus
	BookedAt             time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (b *Booking) GeneratePNRNumber() string {
	return fmt.Sprintf("%s%s", b.TrainScheduleID, b.ID)
}

func (b *Booking) IsCancellable() bool {
	return b.Status == BookingStatusWaitingList || b.Status == BookingStatusConfirmed
}

func (b *Booking) IsConfirmed() bool {
	return b.Status == BookingStatusConfirmed
}
