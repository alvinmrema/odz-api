package betslips

import (
	"time"

	"github.com/google/uuid"
)

type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
	StatusExpired   Status = "expired"
	StatusArchived  Status = "archived"
)

type Bookmaker struct {
	ID       uuid.UUID
	Name     string
	Code     string
	IsActive bool
}

type DiscoveryTipster struct {
	UserID      uuid.UUID
	DisplayName string
}

type TipsterPerformance struct {
	PublishedBetslips int
	SettledBetslips   int
	WonBetslips       int
	LostBetslips      int
	VoidBetslips      int
	BetslipWinRate    float64
	AverageOdds       float64
	RecentForm        []string
	SettledLegs       int
	WonLegs           int
	LostLegs          int
	VoidLegs          int
	LegWinRate        float64
}

type DiscoveryBookmaker struct {
	ID   uuid.UUID
	Name string
	Code string
}

type Betslip struct {
	ID            uuid.UUID
	TipsterUserID uuid.UUID
	BookmakerID   uuid.UUID
	Title         string
	Description   *string
	TotalOdds     float64
	StakePrice    float64
	RiskLevel     RiskLevel
	Sport         string
	Status        Status
	ExpiresAt     time.Time
	PublishedAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CreateBetslip struct {
	ID            uuid.UUID
	TipsterUserID uuid.UUID
	BookmakerID   uuid.UUID
	Title         string
	Description   *string
	TotalOdds     float64
	StakePrice    float64
	RiskLevel     RiskLevel
	Sport         string
	Status        Status
	ExpiresAt     time.Time
	PublishedAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type BetslipUpdate struct {
	ID             uuid.UUID
	TipsterUserID  uuid.UUID
	SetBookmakerID bool
	BookmakerID    *uuid.UUID
	SetTitle       bool
	Title          *string
	SetDescription bool
	Description    *string
	SetTotalOdds   bool
	TotalOdds      *float64
	SetStakePrice  bool
	StakePrice     *float64
	SetRiskLevel   bool
	RiskLevel      *RiskLevel
	SetSport       bool
	Sport          *string
	SetExpiresAt   bool
	ExpiresAt      *time.Time
	UpdatedAt      time.Time
}

type PublishUpdate struct {
	ID            uuid.UUID
	TipsterUserID uuid.UUID
	Status        Status
	PublishedAt   time.Time
	UpdatedAt     time.Time
}

type Leg struct {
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

type CreateLeg struct {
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

type LegUpdate struct {
	ID               uuid.UUID
	BetslipID        uuid.UUID
	SetPosition      bool
	Position         *int
	SetEventName     bool
	EventName        *string
	SetMarketType    bool
	MarketType       *string
	SetSelection     bool
	Selection        *string
	SetOdds          bool
	Odds             *float64
	SetEventStartsAt bool
	EventStartsAt    *time.Time
}

type DiscoveryFilter struct {
	Query         *string
	BookmakerID   *uuid.UUID
	TipsterUserID *uuid.UUID
	Sport         *string
	RiskLevel     *RiskLevel
	Limit         int
	Offset        int
	Now           time.Time
}

type DiscoveryAccess struct {
	ViewerUserID *uuid.UUID
	IsPurchased  bool
	IsExpired    bool
	IsLocked     bool
}
