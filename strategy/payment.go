package strategy

import (
	"fmt"
	"math/rand"
	"time"
	"trainPlatformSystem/domain"
)

// PaymentDetails contains info needed to process payment
type PaymentDetails struct {
	BookingID string
	UserID    string
	Amount    float64
	Method    domain.PaymentMethod

	// Method-specific fields
	UPIId      string // For UPI
	CardNumber string // For Card (masked)
	CardExpiry string // MM/YY
	BankCode   string // For NetBanking
	WalletID   string // For Wallet
}

// PaymentResult contains the result of payment processing
type PaymentResult struct {
	Success       bool
	TransactionID string
	Message       string
	ProcessedAt   time.Time
}

// PaymentStrategy interface for processing payments
type PaymentStrategy interface {
	ProcessPayment(details *PaymentDetails) (*PaymentResult, error)
	ValidateDetails(details *PaymentDetails) error
	RefundPayment(transactionID string, amount float64) (*PaymentResult, error)
	GetMethodName() string
}

// generateTransactionID creates a unique transaction ID
func generateTransactionID(prefix string) string {
	timestamp := time.Now().UnixNano()
	random := rand.Intn(10000)
	return fmt.Sprintf("%s%d%04d", prefix, timestamp, random)
}

// ==================== UPI Payment ====================

type UPIPayment struct{}

func NewUPIPayment() *UPIPayment {
	return &UPIPayment{}
}

func (p *UPIPayment) ValidateDetails(details *PaymentDetails) error {
	if details.UPIId == "" {
		return domain.ErrValidation{Field: "upi_id", Message: "UPI ID is required"}
	}
	// Basic UPI ID format validation (name@bank)
	if len(details.UPIId) < 5 {
		return domain.ErrValidation{Field: "upi_id", Message: "invalid UPI ID format"}
	}
	return nil
}

func (p *UPIPayment) ProcessPayment(details *PaymentDetails) (*PaymentResult, error) {
	if err := p.ValidateDetails(details); err != nil {
		return nil, err
	}

	// Simulate UPI payment processing
	// In real implementation, this would call UPI gateway API
	time.Sleep(100 * time.Millisecond) // Simulate network latency

	// Simulate 95% success rate
	success := rand.Float32() < 0.95

	result := &PaymentResult{
		Success:       success,
		TransactionID: generateTransactionID("UPI"),
		ProcessedAt:   time.Now(),
	}

	if success {
		result.Message = "UPI payment successful"
	} else {
		result.Message = "UPI payment failed: transaction declined"
	}

	return result, nil
}

func (p *UPIPayment) RefundPayment(transactionID string, amount float64) (*PaymentResult, error) {
	// Simulate refund processing
	time.Sleep(50 * time.Millisecond)

	return &PaymentResult{
		Success:       true,
		TransactionID: generateTransactionID("UPI-REF"),
		Message:       fmt.Sprintf("Refund of %.2f initiated for transaction %s", amount, transactionID),
		ProcessedAt:   time.Now(),
	}, nil
}

func (p *UPIPayment) GetMethodName() string {
	return "UPI"
}

// ==================== Card Payment ====================

type CardPayment struct{}

func NewCardPayment() *CardPayment {
	return &CardPayment{}
}

func (p *CardPayment) ValidateDetails(details *PaymentDetails) error {
	if details.CardNumber == "" {
		return domain.ErrValidation{Field: "card_number", Message: "card number is required"}
	}
	if len(details.CardNumber) < 13 || len(details.CardNumber) > 19 {
		return domain.ErrValidation{Field: "card_number", Message: "invalid card number length"}
	}
	if details.CardExpiry == "" {
		return domain.ErrValidation{Field: "card_expiry", Message: "card expiry is required"}
	}
	return nil
}

func (p *CardPayment) ProcessPayment(details *PaymentDetails) (*PaymentResult, error) {
	if err := p.ValidateDetails(details); err != nil {
		return nil, err
	}

	// Simulate card payment processing
	time.Sleep(150 * time.Millisecond) // Card processing takes longer

	// Simulate 90% success rate
	success := rand.Float32() < 0.90

	result := &PaymentResult{
		Success:       success,
		TransactionID: generateTransactionID("CARD"),
		ProcessedAt:   time.Now(),
	}

	if success {
		result.Message = "Card payment successful"
	} else {
		result.Message = "Card payment failed: insufficient funds or declined"
	}

	return result, nil
}

func (p *CardPayment) RefundPayment(transactionID string, amount float64) (*PaymentResult, error) {
	time.Sleep(100 * time.Millisecond)

	return &PaymentResult{
		Success:       true,
		TransactionID: generateTransactionID("CARD-REF"),
		Message:       fmt.Sprintf("Card refund of %.2f initiated for transaction %s (3-5 business days)", amount, transactionID),
		ProcessedAt:   time.Now(),
	}, nil
}

func (p *CardPayment) GetMethodName() string {
	return "Card"
}

// ==================== NetBanking Payment ====================

type NetBankingPayment struct {
	supportedBanks map[string]string // bankCode -> bankName
}

func NewNetBankingPayment() *NetBankingPayment {
	return &NetBankingPayment{
		supportedBanks: map[string]string{
			"SBI":   "State Bank of India",
			"HDFC":  "HDFC Bank",
			"ICIC":  "ICICI Bank",
			"AXIS":  "Axis Bank",
			"PNB":   "Punjab National Bank",
			"BOB":   "Bank of Baroda",
			"KOTAK": "Kotak Mahindra Bank",
		},
	}
}

func (p *NetBankingPayment) ValidateDetails(details *PaymentDetails) error {
	if details.BankCode == "" {
		return domain.ErrValidation{Field: "bank_code", Message: "bank code is required"}
	}
	if _, exists := p.supportedBanks[details.BankCode]; !exists {
		return domain.ErrValidation{Field: "bank_code", Message: "unsupported bank"}
	}
	return nil
}

func (p *NetBankingPayment) ProcessPayment(details *PaymentDetails) (*PaymentResult, error) {
	if err := p.ValidateDetails(details); err != nil {
		return nil, err
	}

	// Simulate netbanking redirect and processing
	time.Sleep(200 * time.Millisecond)

	// Simulate 85% success rate
	success := rand.Float32() < 0.85

	result := &PaymentResult{
		Success:       success,
		TransactionID: generateTransactionID("NB"),
		ProcessedAt:   time.Now(),
	}

	if success {
		bankName := p.supportedBanks[details.BankCode]
		result.Message = fmt.Sprintf("NetBanking payment via %s successful", bankName)
	} else {
		result.Message = "NetBanking payment failed: session timeout or authentication failed"
	}

	return result, nil
}

func (p *NetBankingPayment) RefundPayment(transactionID string, amount float64) (*PaymentResult, error) {
	time.Sleep(100 * time.Millisecond)

	return &PaymentResult{
		Success:       true,
		TransactionID: generateTransactionID("NB-REF"),
		Message:       fmt.Sprintf("NetBanking refund of %.2f initiated for transaction %s (5-7 business days)", amount, transactionID),
		ProcessedAt:   time.Now(),
	}, nil
}

func (p *NetBankingPayment) GetMethodName() string {
	return "NetBanking"
}

// ==================== Wallet Payment ====================

type WalletPayment struct{}

func NewWalletPayment() *WalletPayment {
	return &WalletPayment{}
}

func (p *WalletPayment) ValidateDetails(details *PaymentDetails) error {
	if details.WalletID == "" {
		return domain.ErrValidation{Field: "wallet_id", Message: "wallet ID is required"}
	}
	return nil
}

func (p *WalletPayment) ProcessPayment(details *PaymentDetails) (*PaymentResult, error) {
	if err := p.ValidateDetails(details); err != nil {
		return nil, err
	}

	// Simulate wallet payment (fastest)
	time.Sleep(50 * time.Millisecond)

	// Simulate 98% success rate (wallet payments are reliable)
	success := rand.Float32() < 0.98

	result := &PaymentResult{
		Success:       success,
		TransactionID: generateTransactionID("WAL"),
		ProcessedAt:   time.Now(),
	}

	if success {
		result.Message = "Wallet payment successful"
	} else {
		result.Message = "Wallet payment failed: insufficient balance"
	}

	return result, nil
}

func (p *WalletPayment) RefundPayment(transactionID string, amount float64) (*PaymentResult, error) {
	time.Sleep(30 * time.Millisecond)

	return &PaymentResult{
		Success:       true,
		TransactionID: generateTransactionID("WAL-REF"),
		Message:       fmt.Sprintf("Wallet refund of %.2f credited instantly for transaction %s", amount, transactionID),
		ProcessedAt:   time.Now(),
	}, nil
}

func (p *WalletPayment) GetMethodName() string {
	return "Wallet"
}

// ==================== Payment Strategy Factory ====================

// GetPaymentStrategy returns the appropriate payment strategy based on method
func GetPaymentStrategy(method domain.PaymentMethod) (PaymentStrategy, error) {
	switch method {
	case domain.PaymentMethodUPI:
		return NewUPIPayment(), nil
	case domain.PaymentMethodCreditCard, domain.PaymentMethodDebitCard:
		return NewCardPayment(), nil
	case domain.PaymentMethodNetBanking:
		return NewNetBankingPayment(), nil
	case domain.PaymentMethodWallet:
		return NewWalletPayment(), nil
	default:
		return nil, domain.ErrValidation{Field: "payment_method", Message: "unsupported payment method"}
	}
}
