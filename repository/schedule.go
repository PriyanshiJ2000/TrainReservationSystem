package repository

import (
	"context"
	"sort"
	"sync"
	"time"
	"trainPlatformSystem/domain"

	"github.com/google/uuid"
)

// TrainSearchResult represents a train found for a search query
type TrainSearchResult struct {
	Schedule        *domain.TrainSchedule
	SourceStop      *domain.StationStop
	DestinationStop *domain.StationStop
	Duration        time.Duration // Travel time from source to destination
	DistanceKM      float64       // Distance between source and destination
}

type ScheduleRepository interface {
	// Train Schedule operations
	CreateSchedule(ctx context.Context, schedule *domain.TrainSchedule) error
	GetScheduleByID(ctx context.Context, id string) (*domain.TrainSchedule, error)
	GetSchedulesByTrainID(ctx context.Context, trainID string) ([]*domain.TrainSchedule, error)
	UpdateScheduleStatus(ctx context.Context, id string, status domain.TrainScheduleStatus) error
	DeleteSchedule(ctx context.Context, id string) error

	// Station Stop operations
	AddStationStop(ctx context.Context, stop *domain.StationStop) error
	GetStopsByScheduleID(ctx context.Context, scheduleID string) ([]*domain.StationStop, error)
	GetStopByStationAndSchedule(ctx context.Context, scheduleID, stationID string) (*domain.StationStop, error)
	UpdatePlatformAssignment(ctx context.Context, stopID, platformID string) error
	GetStopByID(ctx context.Context, id string) (*domain.StationStop, error)

	// Train Search - finds trains from source to destination on a given travel date
	// This searches by when train ARRIVES at source station, not when it departs from origin
	SearchTrains(ctx context.Context, sourceStationID, destStationID string, travelDate time.Time) ([]*TrainSearchResult, error)
}

type scheduleRepository struct {
	mu sync.RWMutex

	schedules          map[string]*domain.TrainSchedule   // scheduleID -> schedule
	schedulesByTrainID map[string][]*domain.TrainSchedule // trainID -> schedules

	stops             map[string]*domain.StationStop   // stopID -> stop
	stopsByScheduleID map[string][]*domain.StationStop // scheduleID -> stops (ordered by StopOrder)

	// Index for train search: finds stops at a station on a specific date
	// Key: "stationID:2006-01-02" -> list of stops arriving at that station on that date
	stopsByStationAndDate map[string][]*domain.StationStop
}

func NewScheduleRepository() ScheduleRepository {
	return &scheduleRepository{
		schedules:             make(map[string]*domain.TrainSchedule),
		schedulesByTrainID:    make(map[string][]*domain.TrainSchedule),
		stops:                 make(map[string]*domain.StationStop),
		stopsByScheduleID:     make(map[string][]*domain.StationStop),
		stopsByStationAndDate: make(map[string][]*domain.StationStop),
	}
}

// ==================== Train Schedule Operations ====================

func (r *scheduleRepository) CreateSchedule(ctx context.Context, schedule *domain.TrainSchedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	schedule.ID = uuid.New().String()
	schedule.Status = domain.TrainScheduleStatusActive
	schedule.CreatedAt = time.Now()
	schedule.UpdatedAt = time.Now()

	r.schedules[schedule.ID] = schedule
	r.schedulesByTrainID[schedule.TrainID] = append(r.schedulesByTrainID[schedule.TrainID], schedule)

	return nil
}

func (r *scheduleRepository) GetScheduleByID(ctx context.Context, id string) (*domain.TrainSchedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	schedule, exists := r.schedules[id]
	if !exists {
		return nil, domain.ErrScheduleNotFound{ScheduleID: id}
	}
	return schedule, nil
}

func (r *scheduleRepository) GetSchedulesByTrainID(ctx context.Context, trainID string) ([]*domain.TrainSchedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	schedules, exists := r.schedulesByTrainID[trainID]
	if !exists || len(schedules) == 0 {
		return []*domain.TrainSchedule{}, nil
	}
	return schedules, nil
}

func (r *scheduleRepository) UpdateScheduleStatus(ctx context.Context, id string, status domain.TrainScheduleStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	schedule, exists := r.schedules[id]
	if !exists {
		return domain.ErrScheduleNotFound{ScheduleID: id}
	}

	schedule.Status = status
	schedule.UpdatedAt = time.Now()
	return nil
}

func (r *scheduleRepository) DeleteSchedule(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	schedule, exists := r.schedules[id]
	if !exists {
		return domain.ErrScheduleNotFound{ScheduleID: id}
	}

	// Remove from schedulesByTrainID
	trainSchedules := r.schedulesByTrainID[schedule.TrainID]
	for i, s := range trainSchedules {
		if s.ID == id {
			r.schedulesByTrainID[schedule.TrainID] = append(trainSchedules[:i], trainSchedules[i+1:]...)
			break
		}
	}

	// Delete all stops for this schedule and remove from stopsByStationAndDate index
	for _, stop := range r.stopsByScheduleID[id] {
		// Remove from stopsByStationAndDate
		stationDateKey := stop.StationID + ":" + stop.ArrivalTime.Format("2006-01-02")
		stationStops := r.stopsByStationAndDate[stationDateKey]
		for i, s := range stationStops {
			if s.ID == stop.ID {
				r.stopsByStationAndDate[stationDateKey] = append(stationStops[:i], stationStops[i+1:]...)
				break
			}
		}
		delete(r.stops, stop.ID)
	}
	delete(r.stopsByScheduleID, id)

	// Delete schedule
	delete(r.schedules, id)

	return nil
}

// ==================== Station Stop Operations ====================

func (r *scheduleRepository) AddStationStop(ctx context.Context, stop *domain.StationStop) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Verify schedule exists
	_, exists := r.schedules[stop.TrainScheduleID]
	if !exists {
		return domain.ErrScheduleNotFound{ScheduleID: stop.TrainScheduleID}
	}

	stop.ID = uuid.New().String()
	stop.CreatedAt = time.Now()
	stop.UpdatedAt = time.Now()

	r.stops[stop.ID] = stop
	r.stopsByScheduleID[stop.TrainScheduleID] = append(r.stopsByScheduleID[stop.TrainScheduleID], stop)

	// Sort stops by StopOrder to maintain route sequence
	sort.Slice(r.stopsByScheduleID[stop.TrainScheduleID], func(i, j int) bool {
		return r.stopsByScheduleID[stop.TrainScheduleID][i].StopOrder < r.stopsByScheduleID[stop.TrainScheduleID][j].StopOrder
	})

	// Index by station + arrival date for train search
	// This allows finding "which trains stop at station X on date Y"
	stationDateKey := stop.StationID + ":" + stop.ArrivalTime.Format("2006-01-02")
	r.stopsByStationAndDate[stationDateKey] = append(r.stopsByStationAndDate[stationDateKey], stop)

	return nil
}

func (r *scheduleRepository) GetStopsByScheduleID(ctx context.Context, scheduleID string) ([]*domain.StationStop, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stops, exists := r.stopsByScheduleID[scheduleID]
	if !exists || len(stops) == 0 {
		return []*domain.StationStop{}, nil
	}
	return stops, nil
}

func (r *scheduleRepository) GetStopByStationAndSchedule(ctx context.Context, scheduleID, stationID string) (*domain.StationStop, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stops, exists := r.stopsByScheduleID[scheduleID]
	if !exists {
		return nil, domain.ErrScheduleNotFound{ScheduleID: scheduleID}
	}

	for _, stop := range stops {
		if stop.StationID == stationID {
			return stop, nil
		}
	}

	return nil, domain.ErrInvalidRoute{
		SourceStationID: stationID,
		DestStationID:   "",
		Reason:          "station not found in schedule route",
	}
}

func (r *scheduleRepository) UpdatePlatformAssignment(ctx context.Context, stopID, platformID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	stop, exists := r.stops[stopID]
	if !exists {
		return domain.ErrInvalidRoute{
			Reason: "station stop not found",
		}
	}

	stop.PlatformID = platformID
	stop.UpdatedAt = time.Now()
	return nil
}

func (r *scheduleRepository) GetStopByID(ctx context.Context, id string) (*domain.StationStop, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stop, exists := r.stops[id]
	if !exists {
		return nil, domain.ErrInvalidRoute{
			Reason: "station stop not found",
		}
	}
	return stop, nil
}

// SearchTrains finds all trains traveling from source to destination on a given travel date.
//
// # Algorithm Overview
//
// This search algorithm uses a reverse index (stopsByStationAndDate) to efficiently find
// trains that stop at a given station on a specific date. The key insight is that we search
// by when the train ARRIVES at the source station, not when it departs from its origin.
//
// # Why Search by Arrival Date?
//
// Consider this scenario:
//
//	Train 12301 - Rajdhani Express
//	├── Dec 14, 6:00 PM  → Departs Chennai (Origin)     [DepartureDate = Dec 14]
//	├── Dec 15, 8:00 AM  → Arrives Delhi                [User wants to board HERE]
//	└── Dec 15, 10:00 PM → Arrives Mumbai               [User's destination]
//
// If user searches "Delhi → Mumbai on Dec 15", a naive search by TrainSchedule.DepartureDate
// would miss this train (because DepartureDate = Dec 14). Our algorithm correctly finds it
// by indexing stops by their arrival date at each station.
//
// # Data Structure
//
//	stopsByStationAndDate: map[string][]*StationStop
//	Key format: "stationID:YYYY-MM-DD"
//	Example: "DELHI_ID:2024-12-15" → [stop1, stop2, ...]
//
// # Algorithm Steps
//
//  1. BUILD KEY: Construct lookup key from sourceStationID + travelDate
//     Key = "sourceStationID:2024-12-15"
//
//  2. FIND SOURCE STOPS: O(1) lookup to get all train stops at source station on that date
//     sourceStops = stopsByStationAndDate[key]
//
//  3. FOR EACH SOURCE STOP:
//     a. Get the parent schedule (verify it's active)
//     b. Get all stops in this schedule's route
//     c. Search for destination station with StopOrder > source's StopOrder
//     d. If found, this is a valid train result
//
//  4. SORT RESULTS: Order by departure time from source station
//
// # Complexity Analysis
//
//	Time:  O(S × R) where S = stops at source on date, R = avg route length
//	Space: O(S) for results
//
//	With proper indexing, S is typically small (10-50 trains per station per day)
//	R is bounded (typically 20-50 stops per train route)
//
// # Edge Cases Handled
//
//   - Multi-day journeys: Train departing Day N arrives at user's station on Day N+1
//   - Route direction: Only matches if source comes BEFORE destination (StopOrder check)
//   - Cancelled schedules: Filters out inactive schedules
//   - No results: Returns empty slice (not error) for valid but empty searches
//
// # Example
//
//	Input:  SearchTrains(ctx, "DELHI_ID", "MUMBAI_ID", "2024-12-15")
//	Output: [
//	  {
//	    Schedule: {TrainID: "12301", ...},
//	    SourceStop: {StationID: "DELHI_ID", DepartureTime: "Dec 15, 8:15 AM", StopOrder: 2},
//	    DestinationStop: {StationID: "MUMBAI_ID", ArrivalTime: "Dec 15, 10:00 PM", StopOrder: 5},
//	    Duration: 13h45m,
//	    DistanceKM: 1400,
//	  },
//	  ...
//	]
func (r *scheduleRepository) SearchTrains(ctx context.Context, sourceStationID, destStationID string, travelDate time.Time) ([]*TrainSearchResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Step 1: Build lookup key from source station + travel date
	// Format: "stationID:YYYY-MM-DD"
	stationDateKey := sourceStationID + ":" + travelDate.Format("2006-01-02")

	// Step 2: O(1) lookup - find all train stops at source station on this date
	sourceStops, exists := r.stopsByStationAndDate[stationDateKey]
	if !exists || len(sourceStops) == 0 {
		return []*TrainSearchResult{}, nil // No trains stop at this station on this date
	}

	var results []*TrainSearchResult

	// Step 3: For each stop at source station, check if destination is reachable
	for _, sourceStop := range sourceStops {
		// 3a: Get the parent schedule and verify it's active
		schedule, exists := r.schedules[sourceStop.TrainScheduleID]
		if !exists || schedule.Status != domain.TrainScheduleStatusActive {
			continue // Skip cancelled or missing schedules
		}

		// 3b: Get the complete route (all stops for this schedule)
		scheduleStops := r.stopsByScheduleID[sourceStop.TrainScheduleID]

		// 3c: Search for destination station in the route
		// CRITICAL: Destination must have StopOrder > source's StopOrder
		// This ensures we're traveling in the correct direction
		var destStop *domain.StationStop
		for _, stop := range scheduleStops {
			if stop.StationID == destStationID && stop.StopOrder > sourceStop.StopOrder {
				destStop = stop
				break
			}
		}

		// 3d: If destination found after source, add to results
		if destStop != nil {
			result := &TrainSearchResult{
				Schedule:        schedule,
				SourceStop:      sourceStop,
				DestinationStop: destStop,
				// Calculate travel duration: from boarding to arrival
				Duration: destStop.ArrivalTime.Sub(sourceStop.DepartureTime),
				// Calculate distance: used for fare calculation
				DistanceKM: destStop.DistanceFromOriginKM - sourceStop.DistanceFromOriginKM,
			}
			results = append(results, result)
		}
	}

	// Step 4: Sort results by departure time (earliest first)
	// This gives users trains in chronological order
	sort.Slice(results, func(i, j int) bool {
		return results[i].SourceStop.DepartureTime.Before(results[j].SourceStop.DepartureTime)
	})

	return results, nil
}
