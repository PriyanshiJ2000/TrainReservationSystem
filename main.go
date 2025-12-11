package main

import (
	"context"
	"fmt"
	"log"
	"time"
	"trainPlatformSystem/domain"
	"trainPlatformSystem/repository"
	"trainPlatformSystem/service"
	"trainPlatformSystem/strategy"
)

func main() {
	ctx := context.Background()

	// Initialize repositories
	stationRepo := repository.NewStationRepository()
	trainRepo := repository.NewTrainRepository()
	scheduleRepo := repository.NewScheduleRepository()
	bookingRepo := repository.NewBookingRepository()
	paymentRepo := repository.NewPaymentRepository()

	// Initialize services
	adminService := service.NewAdminService(stationRepo, trainRepo, scheduleRepo)
	pricingStrategy := strategy.NewDistanceBasedPricing()
	bookingService := service.NewBookingService(
		stationRepo, trainRepo, scheduleRepo, bookingRepo, paymentRepo, pricingStrategy,
	)

	fmt.Println("🚂 Train Platform Management System")
	fmt.Println("====================================\n")

	// ==================== ADMIN: Setup Stations ====================
	fmt.Println("📍 Setting up Stations...")

	stations := []*domain.Station{
		{Name: "New Delhi", Code: "NDLS", City: "New Delhi", State: "Delhi", PlatformCount: 16},
		{Name: "Mumbai Central", Code: "MMCT", City: "Mumbai", State: "Maharashtra", PlatformCount: 10},
		{Name: "Chennai Central", Code: "MAS", City: "Chennai", State: "Tamil Nadu", PlatformCount: 12},
		{Name: "Howrah Junction", Code: "HWH", City: "Kolkata", State: "West Bengal", PlatformCount: 23},
		{Name: "Bangalore City", Code: "SBC", City: "Bangalore", State: "Karnataka", PlatformCount: 10},
	}

	for _, station := range stations {
		if err := adminService.RegisterStation(ctx, station); err != nil {
			log.Printf("Error registering station %s: %v\n", station.Name, err)
		}
	}

	allStations, _ := adminService.GetAllStations(ctx)
	fmt.Printf("✅ Registered %d stations\n\n", len(allStations))

	// ==================== ADMIN: Setup Trains ====================
	fmt.Println("🚆 Setting up Trains...")

	// Get station references
	delhi, _ := adminService.GetStationByCode(ctx, "NDLS")
	mumbai, _ := adminService.GetStationByCode(ctx, "MMCT")
	chennai, _ := adminService.GetStationByCode(ctx, "MAS")

	// Register train
	rajdhani := &domain.Train{
		Name:         "Rajdhani Express",
		Number:       "12301",
		Description:  "Premium superfast train",
		TotalCoaches: 20,
	}
	if err := adminService.RegisterTrain(ctx, rajdhani); err != nil {
		log.Fatalf("Error registering train: %v", err)
	}

	train, _ := adminService.GetTrainByNumber(ctx, "12301")
	fmt.Printf("✅ Registered train: %s (%s)\n", train.Name, train.Number)

	// Add coaches
	coaches := []struct {
		class domain.TrainClass
		seats int
		count int
	}{
		{domain.AC1, 24, 2},
		{domain.AC2, 48, 4},
		{domain.AC3, 64, 6},
		{domain.SL, 72, 8},
	}

	for _, c := range coaches {
		for i := 0; i < c.count; i++ {
			coach := &domain.Coach{
				Class:      c.class,
				TotalSeats: c.seats,
			}
			_ = adminService.AddCoachToTrain(ctx, train.ID, coach)
		}
	}

	trainCoaches, _ := adminService.GetCoachesByTrain(ctx, train.ID)
	fmt.Printf("✅ Added %d coaches to train\n", len(trainCoaches))

	// Set class pricing
	classConfigs := []*domain.ClassConfig{
		{TrainID: train.ID, Class: domain.AC1, BasePricePerKM: 4.0, AvailableSeats: 48},
		{TrainID: train.ID, Class: domain.AC2, BasePricePerKM: 2.5, AvailableSeats: 192},
		{TrainID: train.ID, Class: domain.AC3, BasePricePerKM: 1.8, AvailableSeats: 384},
		{TrainID: train.ID, Class: domain.SL, BasePricePerKM: 0.8, AvailableSeats: 576},
	}

	for _, config := range classConfigs {
		_ = adminService.SetClassConfig(ctx, config)
	}
	fmt.Println("✅ Set class pricing configuration\n")

	// ==================== ADMIN: Create Schedule ====================
	fmt.Println("📅 Creating Train Schedule...")

	// Schedule for tomorrow
	tomorrow := time.Now().AddDate(0, 0, 1).Truncate(24 * time.Hour)

	schedule := &domain.TrainSchedule{
		TrainID:       train.ID,
		DepartureDate: tomorrow,
	}
	if err := adminService.CreateSchedule(ctx, schedule); err != nil {
		log.Fatalf("Error creating schedule: %v", err)
	}

	// Add station stops
	stops := []struct {
		stationID string
		order     int
		arrival   time.Time
		departure time.Time
		distance  float64
	}{
		{delhi.ID, 1, tomorrow.Add(16 * time.Hour), tomorrow.Add(16*time.Hour + 15*time.Minute), 0},
		{chennai.ID, 2, tomorrow.Add(28 * time.Hour), tomorrow.Add(28*time.Hour + 10*time.Minute), 700},
		{mumbai.ID, 3, tomorrow.Add(40 * time.Hour), tomorrow.Add(40*time.Hour + 30*time.Minute), 1400},
	}

	for _, s := range stops {
		stop := &domain.StationStop{
			TrainScheduleID:      schedule.ID,
			StationID:            s.stationID,
			StopOrder:            s.order,
			ArrivalTime:          s.arrival,
			DepartureTime:        s.departure,
			DistanceFromOriginKM: s.distance,
		}
		if err := adminService.AddStationStop(ctx, stop); err != nil {
			log.Printf("Error adding stop: %v", err)
		}
	}

	routeStops, _ := adminService.GetRouteStops(ctx, schedule.ID)
	fmt.Printf("✅ Created schedule with %d stops\n\n", len(routeStops))

	// ==================== USER: Search Trains ====================
	fmt.Println("🔍 User: Searching trains from Delhi to Mumbai...")

	searchDate := tomorrow.Add(16 * time.Hour) // Search by the date train arrives at Delhi
	results, err := bookingService.SearchTrains(ctx, delhi.ID, mumbai.ID, searchDate)
	if err != nil {
		log.Fatalf("Search error: %v", err)
	}

	fmt.Printf("✅ Found %d train(s)\n", len(results))
	for _, result := range results {
		fmt.Printf("   Train: Schedule %s\n", result.Schedule.ID[:8])
		fmt.Printf("   Departure: %s\n", result.SourceStop.DepartureTime.Format("02 Jan 2006, 03:04 PM"))
		fmt.Printf("   Arrival: %s\n", result.DestinationStop.ArrivalTime.Format("02 Jan 2006, 03:04 PM"))
		fmt.Printf("   Duration: %s\n", result.Duration)
		fmt.Printf("   Distance: %.0f km\n\n", result.DistanceKM)
	}

	// ==================== USER: Create Booking ====================
	fmt.Println("📝 User: Creating booking...")

	passengers := []*domain.Passenger{
		{Name: "Rahul Sharma", Age: 28, Gender: "M", IDType: "Aadhar", IDNumber: "1234-5678-9012"},
		{Name: "Priya Sharma", Age: 26, Gender: "F", IDType: "Aadhar", IDNumber: "2345-6789-0123"},
	}

	bookingRequest := &service.CreateBookingRequest{
		UserID:               "user-001",
		TrainScheduleID:      schedule.ID,
		SourceStationID:      delhi.ID,
		DestinationStationID: mumbai.ID,
		Class:                domain.AC2,
		Passengers:           passengers,
	}

	bookingResponse, err := bookingService.CreateBooking(ctx, bookingRequest)
	if err != nil {
		log.Fatalf("Booking error: %v", err)
	}

	fmt.Printf("✅ Booking created!\n")
	fmt.Printf("   PNR: %s\n", bookingResponse.Booking.PNRNumber)
	fmt.Printf("   Status: %s\n", bookingResponse.Booking.Status)
	fmt.Printf("   Passengers: %d\n", bookingResponse.Booking.TotalPassengers)
	fmt.Printf("   Class: %s\n", bookingResponse.Booking.Class)
	fmt.Printf("   Total Fare: ₹%.2f\n", bookingResponse.Booking.TotalAmount)
	if bookingResponse.FareBreakdown != nil {
		fmt.Printf("   Fare per person: ₹%.2f\n", bookingResponse.FareBreakdown.FarePerPerson)
		fmt.Printf("   Distance: %.0f km\n", bookingResponse.FareBreakdown.DistanceKM)
	}
	fmt.Println()

	// ==================== USER: Process Payment ====================
	fmt.Println("💳 User: Processing payment via UPI...")

	paymentDetails := &strategy.PaymentDetails{
		Method: domain.PaymentMethodUPI,
		UPIId:  "rahul@paytm",
	}

	if err := bookingService.ProcessPayment(ctx, bookingResponse.Booking.ID, paymentDetails); err != nil {
		log.Printf("Payment warning: %v", err)
	}

	// Get updated booking
	updatedBooking, _ := bookingService.GetBookingByPNR(ctx, bookingResponse.Booking.PNRNumber)
	fmt.Printf("✅ Payment processed!\n")
	fmt.Printf("   Booking Status: %s\n", updatedBooking.Booking.Status)
	if updatedBooking.Payment != nil {
		fmt.Printf("   Payment Status: %s\n", updatedBooking.Payment.Status)
		fmt.Printf("   Transaction ID: %s\n", updatedBooking.Payment.TransactionID)
	}
	fmt.Println()

	// ==================== USER: View Tickets ====================
	fmt.Println("🎫 Tickets:")
	for i, ticket := range updatedBooking.Tickets {
		fmt.Printf("   Ticket %d:\n", i+1)
		fmt.Printf("      Passenger: %s\n", updatedBooking.Passengers[i].Name)
		fmt.Printf("      Status: %s\n", ticket.Status)
		fmt.Printf("      Coach: %s, Seat: %s\n", ticket.CoachID[:8], ticket.SeatID[:8])
	}
	fmt.Println()

	// ==================== USER: Cancel Booking (Demo) ====================
	fmt.Println("❌ User: Cancelling booking...")

	if err := bookingService.CancelBooking(ctx, updatedBooking.Booking.ID); err != nil {
		log.Printf("Cancel error: %v", err)
	}

	cancelledBooking, _ := bookingService.GetBookingByID(ctx, updatedBooking.Booking.ID)
	fmt.Printf("✅ Booking cancelled!\n")
	fmt.Printf("   Status: %s\n", cancelledBooking.Booking.Status)
	if cancelledBooking.Payment != nil {
		fmt.Printf("   Payment Status: %s (Refund initiated)\n", cancelledBooking.Payment.Status)
	}

	fmt.Println("\n====================================")
	fmt.Println("🎉 Demo completed successfully!")
}

