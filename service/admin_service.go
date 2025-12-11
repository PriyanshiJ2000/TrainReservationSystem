package service

import (
	"context"
	"time"
	"trainPlatformSystem/domain"
	"trainPlatformSystem/repository"
)

// AdminService handles administrative operations
type AdminService interface {
	// Station Management
	RegisterStation(ctx context.Context, station *domain.Station) error
	GetStation(ctx context.Context, stationID string) (*domain.Station, error)
	GetStationByCode(ctx context.Context, code string) (*domain.Station, error)
	GetAllStations(ctx context.Context) ([]*domain.Station, error)
	UpdateStation(ctx context.Context, station *domain.Station) error
	DeleteStation(ctx context.Context, stationID string) error

	// Train Management
	RegisterTrain(ctx context.Context, train *domain.Train) error
	GetTrain(ctx context.Context, trainID string) (*domain.Train, error)
	GetTrainByNumber(ctx context.Context, number string) (*domain.Train, error)
	GetAllTrains(ctx context.Context) ([]*domain.Train, error)
	UpdateTrain(ctx context.Context, train *domain.Train) error
	DeleteTrain(ctx context.Context, trainID string) error

	// Coach Management
	AddCoachToTrain(ctx context.Context, trainID string, coach *domain.Coach) error
	GetCoachesByTrain(ctx context.Context, trainID string) ([]*domain.Coach, error)

	// Class Config (Pricing)
	SetClassConfig(ctx context.Context, config *domain.ClassConfig) error
	GetClassConfig(ctx context.Context, trainID string, class domain.TrainClass) (*domain.ClassConfig, error)

	// Schedule Management
	CreateSchedule(ctx context.Context, schedule *domain.TrainSchedule) error
	AddStationStop(ctx context.Context, stop *domain.StationStop) error
	GetSchedule(ctx context.Context, scheduleID string) (*domain.TrainSchedule, error)
	GetSchedulesByTrain(ctx context.Context, trainID string) ([]*domain.TrainSchedule, error)
	GetRouteStops(ctx context.Context, scheduleID string) ([]*domain.StationStop, error)
	CancelSchedule(ctx context.Context, scheduleID string) error
	AssignPlatform(ctx context.Context, stopID, platformID string) error
}

type adminService struct {
	stationRepo  repository.StationRepository
	trainRepo    repository.TrainRepository
	scheduleRepo repository.ScheduleRepository
}

func NewAdminService(
	stationRepo repository.StationRepository,
	trainRepo repository.TrainRepository,
	scheduleRepo repository.ScheduleRepository,
) AdminService {
	return &adminService{
		stationRepo:  stationRepo,
		trainRepo:    trainRepo,
		scheduleRepo: scheduleRepo,
	}
}

// ==================== Station Management ====================

func (s *adminService) RegisterStation(ctx context.Context, station *domain.Station) error {
	if station.Name == "" {
		return domain.ErrValidation{Field: "name", Message: "station name is required"}
	}
	if station.Code == "" {
		return domain.ErrValidation{Field: "code", Message: "station code is required"}
	}
	if station.PlatformCount <= 0 {
		return domain.ErrValidation{Field: "platform_count", Message: "platform count must be positive"}
	}

	station.CreatedAt = time.Now()
	station.UpdatedAt = time.Now()

	return s.stationRepo.CreateStation(ctx, station)
}

func (s *adminService) GetStation(ctx context.Context, stationID string) (*domain.Station, error) {
	return s.stationRepo.GetStationByID(ctx, stationID)
}

func (s *adminService) GetStationByCode(ctx context.Context, code string) (*domain.Station, error) {
	return s.stationRepo.GetStationByCode(ctx, code)
}

func (s *adminService) GetAllStations(ctx context.Context) ([]*domain.Station, error) {
	return s.stationRepo.GetAllStations(ctx)
}

func (s *adminService) UpdateStation(ctx context.Context, station *domain.Station) error {
	station.UpdatedAt = time.Now()
	return s.stationRepo.UpdateStation(ctx, station)
}

func (s *adminService) DeleteStation(ctx context.Context, stationID string) error {
	return s.stationRepo.DeleteStation(ctx, stationID)
}

// ==================== Train Management ====================

func (s *adminService) RegisterTrain(ctx context.Context, train *domain.Train) error {
	if train.Name == "" {
		return domain.ErrValidation{Field: "name", Message: "train name is required"}
	}
	if train.Number == "" {
		return domain.ErrValidation{Field: "number", Message: "train number is required"}
	}
	if train.TotalCoaches <= 0 {
		return domain.ErrValidation{Field: "total_coaches", Message: "total coaches must be positive"}
	}

	train.CreatedAt = time.Now()
	train.UpdatedAt = time.Now()

	return s.trainRepo.CreateTrain(ctx, train)
}

func (s *adminService) GetTrain(ctx context.Context, trainID string) (*domain.Train, error) {
	return s.trainRepo.GetTrainByID(ctx, trainID)
}

func (s *adminService) GetTrainByNumber(ctx context.Context, number string) (*domain.Train, error) {
	return s.trainRepo.GetTrainByNumber(ctx, number)
}

func (s *adminService) GetAllTrains(ctx context.Context) ([]*domain.Train, error) {
	return s.trainRepo.GetAllTrains(ctx)
}

func (s *adminService) UpdateTrain(ctx context.Context, train *domain.Train) error {
	train.UpdatedAt = time.Now()
	return s.trainRepo.UpdateTrain(ctx, train)
}

func (s *adminService) DeleteTrain(ctx context.Context, trainID string) error {
	return s.trainRepo.DeleteTrain(ctx, trainID)
}

// ==================== Coach Management ====================

func (s *adminService) AddCoachToTrain(ctx context.Context, trainID string, coach *domain.Coach) error {
	if coach.TotalSeats <= 0 {
		return domain.ErrValidation{Field: "total_seats", Message: "total seats must be positive"}
	}
	if !coach.Class.Validate() {
		return domain.ErrValidation{Field: "class", Message: "invalid train class"}
	}

	return s.trainRepo.AddCoach(ctx, trainID, coach)
}

func (s *adminService) GetCoachesByTrain(ctx context.Context, trainID string) ([]*domain.Coach, error) {
	return s.trainRepo.GetCoachByTrainID(ctx, trainID)
}

// ==================== Class Config ====================

func (s *adminService) SetClassConfig(ctx context.Context, config *domain.ClassConfig) error {
	if config.TrainID == "" {
		return domain.ErrValidation{Field: "train_id", Message: "train ID is required"}
	}
	if !config.Class.Validate() {
		return domain.ErrValidation{Field: "class", Message: "invalid train class"}
	}
	if config.BasePricePerKM <= 0 {
		return domain.ErrValidation{Field: "base_price_per_km", Message: "base price must be positive"}
	}

	return s.trainRepo.SetClassConfig(ctx, config)
}

func (s *adminService) GetClassConfig(ctx context.Context, trainID string, class domain.TrainClass) (*domain.ClassConfig, error) {
	return s.trainRepo.GetClassConfig(ctx, trainID, class)
}

// ==================== Schedule Management ====================

func (s *adminService) CreateSchedule(ctx context.Context, schedule *domain.TrainSchedule) error {
	if schedule.TrainID == "" {
		return domain.ErrValidation{Field: "train_id", Message: "train ID is required"}
	}
	if schedule.DepartureDate.IsZero() {
		return domain.ErrValidation{Field: "departure_date", Message: "departure date is required"}
	}

	// Verify train exists
	_, err := s.trainRepo.GetTrainByID(ctx, schedule.TrainID)
	if err != nil {
		return err
	}

	return s.scheduleRepo.CreateSchedule(ctx, schedule)
}

func (s *adminService) AddStationStop(ctx context.Context, stop *domain.StationStop) error {
	if stop.TrainScheduleID == "" {
		return domain.ErrValidation{Field: "train_schedule_id", Message: "schedule ID is required"}
	}
	if stop.StationID == "" {
		return domain.ErrValidation{Field: "station_id", Message: "station ID is required"}
	}
	if stop.StopOrder <= 0 {
		return domain.ErrValidation{Field: "stop_order", Message: "stop order must be positive"}
	}
	if stop.ArrivalTime.IsZero() || stop.DepartureTime.IsZero() {
		return domain.ErrValidation{Field: "time", Message: "arrival and departure times are required"}
	}
	if stop.DepartureTime.Before(stop.ArrivalTime) {
		return domain.ErrValidation{Field: "time", Message: "departure must be after arrival"}
	}

	// Verify station exists
	_, err := s.stationRepo.GetStationByID(ctx, stop.StationID)
	if err != nil {
		return err
	}

	return s.scheduleRepo.AddStationStop(ctx, stop)
}

func (s *adminService) GetSchedule(ctx context.Context, scheduleID string) (*domain.TrainSchedule, error) {
	return s.scheduleRepo.GetScheduleByID(ctx, scheduleID)
}

func (s *adminService) GetSchedulesByTrain(ctx context.Context, trainID string) ([]*domain.TrainSchedule, error) {
	return s.scheduleRepo.GetSchedulesByTrainID(ctx, trainID)
}

func (s *adminService) GetRouteStops(ctx context.Context, scheduleID string) ([]*domain.StationStop, error) {
	return s.scheduleRepo.GetStopsByScheduleID(ctx, scheduleID)
}

func (s *adminService) CancelSchedule(ctx context.Context, scheduleID string) error {
	return s.scheduleRepo.UpdateScheduleStatus(ctx, scheduleID, domain.TrainScheduleStatusCancelled)
}

func (s *adminService) AssignPlatform(ctx context.Context, stopID, platformID string) error {
	return s.scheduleRepo.UpdatePlatformAssignment(ctx, stopID, platformID)
}
