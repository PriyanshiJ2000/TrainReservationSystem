package repository

import (
	"context"
	"sync"
	"trainPlatformSystem/domain"

	"github.com/google/uuid"
)

type StationRepository interface {
	CreateStation(ctx context.Context, station *domain.Station) error
	GetStationByID(ctx context.Context, id string) (*domain.Station, error)
	GetStationByCode(ctx context.Context, code string) (*domain.Station, error)
	UpdateStation(ctx context.Context, station *domain.Station) error
	DeleteStation(ctx context.Context, id string) error
	GetAllStations(ctx context.Context) ([]*domain.Station, error)
}

type stationRepository struct {
	mu        sync.RWMutex
	stations  map[string]*domain.Station  // station id -> station
	platforms map[string]*domain.Platform // platform id -> platform

	// station by code
	stationsByCode       map[string]*domain.Station    // station code -> station
	platformsByStationID map[string][]*domain.Platform // station id -> platforms
}

func NewStationRepository() StationRepository {
	return &stationRepository{
		stations:             make(map[string]*domain.Station),
		platforms:            make(map[string]*domain.Platform),
		stationsByCode:       make(map[string]*domain.Station),
		platformsByStationID: make(map[string][]*domain.Platform),
	}
}

func (r *stationRepository) CreateStation(ctx context.Context, station *domain.Station) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.stationsByCode[station.Code]; exists {
		return domain.ErrStationAlreadyExists{StationCode: station.Code}
	}
	station.ID = uuid.New().String()
	r.stations[station.ID] = station
	r.stationsByCode[station.Code] = station
	for i := 1; i <= station.PlatformCount; i++ {
		platform := &domain.Platform{
			ID:        uuid.New().String(),
			StationID: station.ID,
			Number:    i,
			Status:    domain.PlatformStatusAvailable,
		}
		r.platforms[platform.ID] = platform
		r.platformsByStationID[station.ID] = append(r.platformsByStationID[station.ID], platform)
	}
	return nil
}

func (r *stationRepository) GetStationByID(ctx context.Context, id string) (*domain.Station, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	station, exists := r.stations[id]
	if !exists {
		return nil, domain.ErrStationNotFound{StationID: id}
	}
	return station, nil
}

func (r *stationRepository) GetStationByCode(ctx context.Context, code string) (*domain.Station, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	station, exists := r.stationsByCode[code]
	if !exists {
		return nil, domain.ErrStationNotFound{StationID: code}
	}
	return station, nil
}

func (r *stationRepository) UpdateStation(ctx context.Context, station *domain.Station) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existingStation, exists := r.stations[station.ID]
	if !exists {
		return domain.ErrStationNotFound{StationID: station.ID}
	}
	r.stations[station.ID] = station
	r.stationsByCode[station.Code] = station
	if existingStation.PlatformCount < station.PlatformCount {
		for i := existingStation.PlatformCount + 1; i <= station.PlatformCount; i++ {
			platform := &domain.Platform{
				ID:        uuid.New().String(),
				StationID: station.ID,
				Number:    i,
				Status:    domain.PlatformStatusAvailable,
			}
			r.platforms[platform.ID] = platform
			r.platformsByStationID[station.ID] = append(r.platformsByStationID[station.ID], platform)
		}
	} else if existingStation.PlatformCount > station.PlatformCount {
		for i := existingStation.PlatformCount; i > station.PlatformCount; i-- {
			platform := r.platformsByStationID[station.ID][i-1]
			delete(r.platforms, platform.ID)
			r.platformsByStationID[station.ID] = r.platformsByStationID[station.ID][:i-1]
		}
	}
	return nil
}

func (r *stationRepository) DeleteStation(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	station, exists := r.stations[id]
	if !exists {
		return domain.ErrStationNotFound{StationID: id}
	}
	delete(r.stations, id)
	delete(r.stationsByCode, station.Code)
	for _, platform := range r.platformsByStationID[id] {
		delete(r.platforms, platform.ID)
	}
	delete(r.platformsByStationID, id)
	return nil
}

func (r *stationRepository) GetAllStations(ctx context.Context) ([]*domain.Station, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	stations := make([]*domain.Station, 0, len(r.stations))
	for _, station := range r.stations {
		stations = append(stations, station)
	}
	return stations, nil
}
