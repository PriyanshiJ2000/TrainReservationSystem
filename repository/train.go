package repository

import (
	"context"
	"sync"
	"trainPlatformSystem/domain"

	"github.com/google/uuid"
)

type TrainRepository interface {
	// Train Operations
	CreateTrain(ctx context.Context, train *domain.Train) error
	GetTrainByID(ctx context.Context, id string) (*domain.Train, error)
	GetTrainByNumber(ctx context.Context, number string) (*domain.Train, error)
	UpdateTrain(ctx context.Context, train *domain.Train) error
	DeleteTrain(ctx context.Context, id string) error
	GetAllTrains(ctx context.Context) ([]*domain.Train, error)

	// Coach Operations
	AddCoach(ctx context.Context, trainID string, coach *domain.Coach) error
	GetCoachByID(ctx context.Context, id string) (*domain.Coach, error)
	GetCoachByTrainID(ctx context.Context, trainID string) ([]*domain.Coach, error)
	GetCoachByClass(ctx context.Context, trainID string, class domain.TrainClass) (*domain.Coach, error)
	AvailableSeats(ctx context.Context, coachID string) (int, error)

	// Seat Operations
	AddSeat(ctx context.Context, coachID string, seat *domain.Seat) error
	GetSeatByID(ctx context.Context, id string) (*domain.Seat, error)
	GetSeatByCoachID(ctx context.Context, coachID string) ([]*domain.Seat, error)
	UpdateSeatStatus(ctx context.Context, seatID string, status domain.SeatStatus) error

	// Class Config Operations
	SetClassConfig(ctx context.Context, config *domain.ClassConfig) error
	GetClassConfig(ctx context.Context, trainID string, class domain.TrainClass) (*domain.ClassConfig, error)
}

type trainRepository struct {
	trains        map[string]*domain.Train
	trainByNumber map[string]*domain.Train

	coaches        map[string]*domain.Coach
	coachByTrainID map[string][]*domain.Coach
	coachByClass   map[string]map[string]*domain.Coach

	seats         map[string]*domain.Seat
	seatByCoachID map[string][]*domain.Seat

	classConfigByTrainID map[string]*domain.ClassConfig
	mu                   sync.RWMutex
}

func NewTrainRepository() TrainRepository {
	return &trainRepository{
		mu:                   sync.RWMutex{},
		trains:               make(map[string]*domain.Train),
		trainByNumber:        make(map[string]*domain.Train),
		coaches:              make(map[string]*domain.Coach),
		coachByTrainID:       make(map[string][]*domain.Coach),
		coachByClass:         make(map[string]map[string]*domain.Coach),
		seats:                make(map[string]*domain.Seat),
		seatByCoachID:        make(map[string][]*domain.Seat),
		classConfigByTrainID: make(map[string]*domain.ClassConfig),
	}
}

func (r *trainRepository) CreateTrain(ctx context.Context, train *domain.Train) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.trainByNumber[train.Number]; exists {
		return domain.ErrTrainAlreadyExists{TrainNumber: train.Number}
	}
	train.ID = uuid.New().String()
	r.trains[train.ID] = train
	r.trainByNumber[train.Number] = train
	return nil
}

func (r *trainRepository) GetTrainByID(ctx context.Context, id string) (*domain.Train, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	train, exists := r.trains[id]
	if !exists {
		return nil, domain.ErrTrainNotFound{TrainID: id}
	}
	return train, nil
}

func (r *trainRepository) GetTrainByNumber(ctx context.Context, number string) (*domain.Train, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	train, exists := r.trainByNumber[number]
	if !exists {
		return nil, domain.ErrTrainNotFound{TrainID: "", TrainNumber: number}
	}
	return train, nil
}

func (r *trainRepository) UpdateTrain(ctx context.Context, train *domain.Train) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, exists := r.trains[train.ID]
	if !exists {
		return domain.ErrTrainNotFound{TrainID: train.ID}
	}

	// Handle coach reduction if needed
	existingCoaches := r.coachByTrainID[train.ID]
	if len(existingCoaches) > train.TotalCoaches {
		// delete the extra coaches
		for _, coach := range existingCoaches[train.TotalCoaches:] {
			delete(r.coaches, coach.ID)
			// delete seats for this coach
			for _, seat := range r.seatByCoachID[coach.ID] {
				delete(r.seats, seat.ID)
			}
			delete(r.seatByCoachID, coach.ID)
		}
		r.coachByTrainID[train.ID] = existingCoaches[:train.TotalCoaches]
	}

	r.trains[train.ID] = train
	r.trainByNumber[train.Number] = train
	return nil
}

func (r *trainRepository) DeleteTrain(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	train, exists := r.trains[id]
	if !exists {
		return domain.ErrTrainNotFound{TrainID: id}
	}

	// Delete all coaches and seats first
	for _, coach := range r.coachByTrainID[id] {
		for _, seat := range r.seatByCoachID[coach.ID] {
			delete(r.seats, seat.ID)
		}
		delete(r.seatByCoachID, coach.ID)
		delete(r.coaches, coach.ID)
	}
	delete(r.coachByTrainID, id)

	// Delete train
	delete(r.trainByNumber, train.Number)
	delete(r.trains, id)
	return nil
}

func (r *trainRepository) GetAllTrains(ctx context.Context) ([]*domain.Train, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	trains := make([]*domain.Train, 0, len(r.trains))
	for _, train := range r.trains {
		trains = append(trains, train)
	}
	return trains, nil
}

func (r *trainRepository) AddCoach(ctx context.Context, trainID string, coach *domain.Coach) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	train, exists := r.trains[trainID]
	if !exists {
		return domain.ErrTrainNotFound{TrainID: trainID}
	}

	coaches := r.coachByTrainID[trainID]
	if len(coaches) >= train.TotalCoaches {
		return domain.ErrTrainFull{TrainID: trainID, TrainNumber: train.Number}
	}

	coach.ID = uuid.New().String()
	coach.TrainID = trainID
	// Auto-assign coach number if not provided
	if coach.CoachNumber == 0 {
		coach.CoachNumber = len(coaches) + 1
	}

	// Auto-create seats for the coach
	for i := 1; i <= coach.TotalSeats; i++ {
		seat := &domain.Seat{
			ID:         uuid.New().String(),
			CoachID:    coach.ID,
			SeatNumber: i,
			Status:     domain.SeatStatusAvailable,
		}
		r.seats[seat.ID] = seat
		r.seatByCoachID[coach.ID] = append(r.seatByCoachID[coach.ID], seat)
	}

	r.coaches[coach.ID] = coach
	r.coachByTrainID[trainID] = append(r.coachByTrainID[trainID], coach)
	return nil
}

func (r *trainRepository) GetCoachByID(ctx context.Context, id string) (*domain.Coach, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	coach, exists := r.coaches[id]
	if !exists {
		return nil, domain.ErrCoachNotFound{CoachID: id}
	}
	return coach, nil
}

func (r *trainRepository) GetCoachByTrainID(ctx context.Context, trainID string) ([]*domain.Coach, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	coaches, exists := r.coachByTrainID[trainID]
	if !exists {
		return nil, domain.ErrCoachNotFound{CoachID: trainID}
	}
	return coaches, nil
}

func (r *trainRepository) AddSeat(ctx context.Context, coachID string, seat *domain.Seat) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	coach, exists := r.coaches[coachID]
	if !exists {
		return domain.ErrCoachNotFound{CoachID: coachID}
	}
	seats := r.seatByCoachID[coachID]
	if len(seats) >= coach.TotalSeats {
		return domain.ErrCoachFull{CoachID: coachID}
	}
	seat.ID = uuid.New().String()
	seat.SeatNumber = len(seats) + 1
	seat.Status = domain.SeatStatusAvailable
	r.seats[seat.ID] = seat
	r.seatByCoachID[coachID] = append(r.seatByCoachID[coachID], seat)
	return nil
}

func (r *trainRepository) GetSeatByID(ctx context.Context, id string) (*domain.Seat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seat, exists := r.seats[id]
	if !exists {
		return nil, domain.ErrSeatNotFound{SeatID: id}
	}
	return seat, nil
}

func (r *trainRepository) GetSeatByCoachID(ctx context.Context, coachID string) ([]*domain.Seat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seats, exists := r.seatByCoachID[coachID]
	if !exists {
		return nil, domain.ErrSeatNotFound{SeatID: coachID}
	}
	return seats, nil
}

func (r *trainRepository) UpdateSeatStatus(ctx context.Context, seatID string, status domain.SeatStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	seat, exists := r.seats[seatID]
	if !exists {
		return domain.ErrSeatNotFound{SeatID: seatID}
	}
	seat.Status = status
	r.seats[seatID] = seat
	return nil
}

func (r *trainRepository) SetClassConfig(ctx context.Context, config *domain.ClassConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.classConfigByTrainID[config.TrainID]; exists {
		return domain.ErrClassConfigAlreadyExists{TrainID: config.TrainID, Class: config.Class}
	}
	r.classConfigByTrainID[config.TrainID] = config
	return nil
}

func (r *trainRepository) GetClassConfig(ctx context.Context, trainID string, class domain.TrainClass) (*domain.ClassConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	config, exists := r.classConfigByTrainID[trainID]
	if !exists {
		return nil, domain.ErrClassConfigNotFound{TrainID: trainID, Class: class}
	}
	return config, nil
}

func (r *trainRepository) AvailableSeats(ctx context.Context, coachID string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.coaches[coachID]
	if !exists {
		return 0, domain.ErrCoachNotFound{CoachID: coachID}
	}
	availableSeats := 0
	for _, seat := range r.seatByCoachID[coachID] {
		if seat.Status == domain.SeatStatusAvailable {
			availableSeats++
		}
	}
	return availableSeats, nil
}

func (r *trainRepository) GetCoachByClass(ctx context.Context, trainID string, class domain.TrainClass) (*domain.Coach, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	coaches, exists := r.coachByClass[trainID]
	if !exists {
		return nil, domain.ErrCoachNotFound{CoachID: trainID}
	}
	coach, exists := coaches[string(class)]
	if !exists {
		return nil, domain.ErrCoachNotFound{CoachID: trainID}
	}
	return coach, nil
}
