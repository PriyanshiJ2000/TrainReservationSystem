package domain

type TrainClass string

const (
	SL      TrainClass = "Sleeper"
	General TrainClass = "General"
	AC1     TrainClass = "AC1"
	AC2     TrainClass = "AC2"
	AC3     TrainClass = "AC3"
)

func (t TrainClass) Validate() bool {
	switch t {
	case SL, General, AC1, AC2, AC3:
		return true
	default:
		return false
	}
}

type BookingStatus string

const (
	BookingStatusPending     BookingStatus = "pending"
	BookingStatusConfirmed   BookingStatus = "confirmed"
	BookingStatusCancelled   BookingStatus = "cancelled"
	BookingStatusWaitingList BookingStatus = "waiting_list"
)

func (b BookingStatus) Validate() bool {
	switch b {
	case BookingStatusPending, BookingStatusConfirmed, BookingStatusCancelled, BookingStatusWaitingList:
		return true
	default:
		return false
	}
}

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

func (p PaymentStatus) Validate() bool {
	switch p {
	case PaymentStatusPending, PaymentStatusCompleted, PaymentStatusFailed, PaymentStatusRefunded:
		return true
	default:
		return false
	}
}

type PaymentMethod string

const (
	PaymentMethodCreditCard PaymentMethod = "credit_card"
	PaymentMethodDebitCard  PaymentMethod = "debit_card"
	PaymentMethodUPI        PaymentMethod = "upi"
	PaymentMethodNetBanking PaymentMethod = "net_banking"
	PaymentMethodWallet     PaymentMethod = "wallet"
)

func (p PaymentMethod) Validate() bool {
	switch p {
	case PaymentMethodCreditCard, PaymentMethodDebitCard, PaymentMethodUPI, PaymentMethodNetBanking, PaymentMethodWallet:
		return true
	default:
		return false
	}
}

type PlatformStatus string

const (
	PlatformStatusAvailable   PlatformStatus = "available"
	PlatformStatusOccupied    PlatformStatus = "occupied"
	PlatformStatusMaintenance PlatformStatus = "maintenance"
)

func (p PlatformStatus) Validate() bool {
	switch p {
	case PlatformStatusAvailable, PlatformStatusOccupied, PlatformStatusMaintenance:
		return true
	default:
		return false
	}
}

type SeatStatus string

const (
	SeatStatusAvailable SeatStatus = "available"
	SeatStatusOccupied  SeatStatus = "occupied"
	SeatStatusReserved  SeatStatus = "reserved"
)

func (s SeatStatus) Validate() bool {
	switch s {
	case SeatStatusAvailable, SeatStatusOccupied, SeatStatusReserved:
		return true
	default:
		return false
	}
}
