package domain

import "time"

type Platform struct {
	ID        string
	StationID string
	Number    int
	Status    PlatformStatus
}

type Station struct {
	ID            string
	Name          string
	Code          string
	City          string
	State         string
	PlatformCount int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (s *Station) HasPlatforms() bool {
	return s.PlatformCount > 0
}
