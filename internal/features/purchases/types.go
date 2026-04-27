package purchases

import (
	"time"

	"github.com/google/uuid"
)

type MNO string

const (
	MNOVodacom MNO = "vodacom"
	MNOAirtel  MNO = "airtel"
	MNOYas     MNO = "yas"
	MNOHalotel MNO = "halotel"
)

type Status string

const (
	StatusCreated         Status = "created"
	StatusPendingProvider Status = "pending_provider"
	StatusPendingCustomer Status = "pending_customer"
	StatusConfirmed       Status = "confirmed"
	StatusFailed          Status = "failed"
	StatusExpired         Status = "expired"
	StatusCancelled       Status = "cancelled"
)

type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
)

type User struct {
	ID     uuid.UUID
	Status UserStatus
}

type Betslip struct {
	ID         uuid.UUID
	Title      string
	StakePrice float64
	ExpiresAt  time.Time
}

type PurchaseRequest struct {
	ID                     uuid.UUID
	UserID                 uuid.UUID
	BetslipID              uuid.UUID
	PhoneNumber            string
	MNO                    MNO
	Amount                 float64
	Currency               string
	Status                 Status
	Provider               string
	ProviderReference      string
	ProviderTransactionID  *string
	FailureReason          *string
	RequestedAt            time.Time
	ConfirmedAt            *time.Time
	FailedAt               *time.Time
	ExpiresAt              time.Time
	LastReconciledAt       *time.Time
	ReconciliationAttempts int
	ReconciliationError    *string
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type ReconciliationRunResult struct {
	Checked   int
	Confirmed int
	Failed    int
	Pending   int
	Errored   int
}

type Purchase struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	BetslipID         uuid.UUID
	PurchaseRequestID *uuid.UUID
	Amount            float64
	PurchasedAt       time.Time
	CreatedAt         time.Time
	Betslip           PurchasedBetslip
}

type PurchasedBetslip struct {
	ID                 uuid.UUID
	Title              string
	Description        *string
	TotalOdds          float64
	StakePrice         float64
	RiskLevel          string
	Sport              string
	ExpiresAt          time.Time
	PublishedAt        *time.Time
	TipsterUserID      uuid.UUID
	TipsterDisplayName string
	BookmakerID        uuid.UUID
	BookmakerName      string
	BookmakerCode      string
	Legs               []PurchasedLeg
}

type PurchasedLeg struct {
	ID            uuid.UUID
	BetslipID     uuid.UUID
	Position      int
	EventName     string
	MarketType    string
	Selection     string
	Odds          float64
	EventStartsAt *time.Time
	CreatedAt     time.Time
}

type CreatePurchaseRequest struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	BetslipID         uuid.UUID
	PhoneNumber       string
	MNO               MNO
	Amount            float64
	Currency          string
	Status            Status
	Provider          string
	ProviderReference string
	RequestedAt       time.Time
	ExpiresAt         time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ListFilter struct {
	Status *Status
	Limit  int
	Offset int
}

type PaymentWebhookEvent struct {
	ID                uuid.UUID
	Provider          string
	ProviderEventID   *string
	ProviderReference *string
	PurchaseRequestID *uuid.UUID
	Signature         *string
	Payload           string
	ReceivedAt        time.Time
	ProcessedAt       *time.Time
	ProcessingError   *string
	CreatedAt         time.Time
}
