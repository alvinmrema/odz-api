package adminpayments

import (
	"time"

	"github.com/google/uuid"
)

type PurchaseRequest struct {
	ID                     uuid.UUID
	UserID                 uuid.UUID
	Username               string
	UserPhone              string
	UserEmail              *string
	BetslipID              uuid.UUID
	BetslipTitle           string
	PhoneNumber            string
	MNO                    string
	Amount                 float64
	Currency               string
	Status                 string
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

type Purchase struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	Username          string
	UserPhone         string
	UserEmail         *string
	BetslipID         uuid.UUID
	BetslipTitle      string
	PurchaseRequestID *uuid.UUID
	Amount            float64
	PurchasedAt       time.Time
	CreatedAt         time.Time
}

type ListPurchaseRequestsFilter struct {
	Query             *string
	Status            *string
	UserID            *uuid.UUID
	BetslipID         *uuid.UUID
	ProviderReference *string
	RequestedFrom     *time.Time
	RequestedTo       *time.Time
	Limit             int
	Offset            int
}

type ListPurchasesFilter struct {
	Query         *string
	UserID        *uuid.UUID
	BetslipID     *uuid.UUID
	PurchasedFrom *time.Time
	PurchasedTo   *time.Time
	Limit         int
	Offset        int
}

type AuditLog struct {
	ID           uuid.UUID
	AdminID      *uuid.UUID
	Action       string
	ResourceType string
	ResourceID   *uuid.UUID
	Details      *string
	IPAddress    *string
	UserAgent    *string
	CreatedAt    time.Time
}
