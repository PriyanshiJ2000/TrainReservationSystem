package domain

import "time"

type TrainSchedule struct {
	ID            string
	TrainID       string
	DepartureDate time.Time
	Status        TrainScheduleStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type StationStop struct {
	ID                   string
	TrainScheduleID      string
	StationID            string
	PlatformID           string
	ArrivalTime          time.Time
	DepartureTime        time.Time
	StopOrder            int
	DistanceFromOriginKM float64
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (s *StationStop) GetHaltDuration() time.Duration {
	return s.DepartureTime.Sub(s.ArrivalTime)
}

type TrainScheduleStatus string

const (
	TrainScheduleStatusActive    TrainScheduleStatus = "active"
	TrainScheduleStatusCompleted TrainScheduleStatus = "completed"
	TrainScheduleStatusCancelled TrainScheduleStatus = "cancelled"
)

func (s TrainScheduleStatus) Validate() bool {
	switch s {
	case TrainScheduleStatusActive, TrainScheduleStatusCompleted, TrainScheduleStatusCancelled:
		return true
	default:
		return false
	}
}
