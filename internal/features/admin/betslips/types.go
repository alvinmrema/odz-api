package adminbetslips

import (
	"time"

	"github.com/google/uuid"
)

type BetslipStatus string

const (
	BetslipStatusDraft     BetslipStatus = "draft"
	BetslipStatusPublished BetslipStatus = "published"
	BetslipStatusExpired   BetslipStatus = "expired"
	BetslipStatusArchived  BetslipStatus = "archived"
)

type ResultStatus string

const (
	ResultPending ResultStatus = "pending"
	ResultWon     ResultStatus = "won"
	ResultLost    ResultStatus = "lost"
	ResultVoid    ResultStatus = "void"
)

type TipsterSummary struct {
	UserID      uuid.UUID
	DisplayName string
}

type BookmakerSummary struct {
	ID   uuid.UUID
	Name string
	Code string
}

type Leg struct {
	ID               uuid.UUID
	BetslipID        uuid.UUID
	Position         int
	EventName        string
	MarketType       string
	Selection        string
	Odds             float64
	EventStartsAt    *time.Time
	ResultStatus     ResultStatus
	SettledAt        *time.Time
	SettledByAdminID *uuid.UUID
	CreatedAt        time.Time
}

type Betslip struct {
	ID               uuid.UUID
	TipsterUserID    uuid.UUID
	BookmakerID      uuid.UUID
	Title            string
	Description      *string
	TotalOdds        float64
	StakePrice       float64
	RiskLevel        string
	Sport            string
	Status           BetslipStatus
	ResultStatus     ResultStatus
	ExpiresAt        time.Time
	PublishedAt      *time.Time
	SettledAt        *time.Time
	SettledByAdminID *uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type BetslipRecord struct {
	Betslip   Betslip
	Tipster   TipsterSummary
	Bookmaker BookmakerSummary
	Legs      []Leg
}

type SettlementUpdate struct {
	BetslipID        uuid.UUID
	LegID            uuid.UUID
	ResultStatus     ResultStatus
	SettledAt        *time.Time
	SettledByAdminID *uuid.UUID
}

type DerivedSettlement struct {
	ResultStatus     ResultStatus
	SettledAt        *time.Time
	SettledByAdminID *uuid.UUID
}

type ListFilter struct {
	Query        *string
	Status       *BetslipStatus
	ResultStatus *ResultStatus
	Limit        int
	Offset       int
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
