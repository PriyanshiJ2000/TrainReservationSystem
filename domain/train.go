package domain

import "time"

type Seat struct {
	ID         string
	CoachID    string
	SeatNumber int
	Status     SeatStatus
}

type Coach struct {
	ID          string
	TrainID     string
	CoachNumber int
	Class       TrainClass
	TotalSeats  int
}

type Train struct {
	ID           string
	Name         string
	Number       string
	Description  string
	TotalCoaches int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ClassConfig struct {
	TrainID        string
	Class          TrainClass
	BasePricePerKM float64
	AvailableSeats int
}
