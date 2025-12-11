package strategy

import (
	"trainPlatformSystem/domain"
	"trainPlatformSystem/repository"
)

// FareRequest contains all info needed to calculate fare
type FareRequest struct {
	SearchResult *repository.TrainSearchResult
	ClassConfig  *domain.ClassConfig
	Passengers   int
}

// FareResponse contains the calculated fare breakdown
type FareResponse struct {
	BaseFare        float64 // Base fare per person
	DistanceKM      float64 // Distance traveled
	TotalFare       float64 // Total for all passengers
	FarePerPerson   float64 // Fare per passenger
	ClassMultiplier float64 // Multiplier applied for class
}

// PricingStrategy interface for calculating fare
type PricingStrategy interface {
	CalculateFare(request *FareRequest) *FareResponse
}

// DistanceBasedPricing calculates fare based on distance and class
type DistanceBasedPricing struct {
	// Class multipliers (AC1 > AC2 > AC3 > SL > General)
	classMultipliers map[domain.TrainClass]float64
}

func NewDistanceBasedPricing() *DistanceBasedPricing {
	return &DistanceBasedPricing{
		classMultipliers: map[domain.TrainClass]float64{
			domain.AC1:     3.0, // First AC - highest
			domain.AC2:     2.5, // 2-tier AC
			domain.AC3:     2.0, // 3-tier AC
			domain.SL:      1.0, // Sleeper - base
			domain.General: 0.5, // General - lowest
		},
	}
}

func (p *DistanceBasedPricing) CalculateFare(request *FareRequest) *FareResponse {
	// Calculate distance internally from the search result
	distanceKM := request.SearchResult.DistanceKM
	if distanceKM <= 0 {
		// Fallback: calculate from stops if not set
		distanceKM = request.SearchResult.DestinationStop.DistanceFromOriginKM -
			request.SearchResult.SourceStop.DistanceFromOriginKM
	}

	// Get class multiplier
	multiplier := p.classMultipliers[request.ClassConfig.Class]
	if multiplier == 0 {
		multiplier = 1.0 // Default multiplier
	}

	// Get base price per KM from class config
	basePricePerKM := request.ClassConfig.BasePricePerKM
	if basePricePerKM <= 0 {
		basePricePerKM = 1.0 // Default base price
	}

	// Calculate fares
	baseFare := basePricePerKM * distanceKM
	farePerPerson := baseFare * multiplier
	totalFare := farePerPerson * float64(request.Passengers)

	return &FareResponse{
		BaseFare:        baseFare,
		DistanceKM:      distanceKM,
		ClassMultiplier: multiplier,
		FarePerPerson:   farePerPerson,
		TotalFare:       totalFare,
	}
}

// DynamicPricing adjusts fare based on demand (seat availability)
type DynamicPricing struct {
	basePricing     *DistanceBasedPricing
	demandThreshold float64 // Percentage of seats booked to trigger surge
	surgeMultiplier float64 // Additional multiplier when demand is high
}

func NewDynamicPricing(demandThreshold, surgeMultiplier float64) *DynamicPricing {
	return &DynamicPricing{
		basePricing:     NewDistanceBasedPricing(),
		demandThreshold: demandThreshold,
		surgeMultiplier: surgeMultiplier,
	}
}

func (p *DynamicPricing) CalculateFare(request *FareRequest) *FareResponse {
	// Get base fare first
	response := p.basePricing.CalculateFare(request)

	// Check if demand-based surge applies
	totalSeats := request.ClassConfig.AvailableSeats
	if totalSeats > 0 {
		// This would need actual booked seats count from booking service
		// For now, we just return base calculation
		// In real implementation:
		// bookedPercentage := float64(bookedSeats) / float64(totalSeats)
		// if bookedPercentage >= p.demandThreshold {
		//     response.TotalFare *= p.surgeMultiplier
		//     response.FarePerPerson *= p.surgeMultiplier
		// }
	}

	return response
}

// TatkalPricing applies Tatkal (urgent booking) charges
type TatkalPricing struct {
	basePricing   *DistanceBasedPricing
	tatkalCharges map[domain.TrainClass]float64 // Fixed charges per class
}

func NewTatkalPricing() *TatkalPricing {
	return &TatkalPricing{
		basePricing: NewDistanceBasedPricing(),
		tatkalCharges: map[domain.TrainClass]float64{
			domain.AC1:     400.0,
			domain.AC2:     300.0,
			domain.AC3:     250.0,
			domain.SL:      100.0,
			domain.General: 50.0,
		},
	}
}

func (p *TatkalPricing) CalculateFare(request *FareRequest) *FareResponse {
	response := p.basePricing.CalculateFare(request)

	// Add tatkal charges
	tatkalCharge := p.tatkalCharges[request.ClassConfig.Class]
	response.FarePerPerson += tatkalCharge
	response.TotalFare = response.FarePerPerson * float64(request.Passengers)

	return response
}
