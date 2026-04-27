package tipsters

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusIssued    Status = "issued"
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
	StatusRevoked   Status = "revoked"
)

type Profile struct {
	UserID        uuid.UUID
	DisplayName   string
	Bio           *string
	CategorySlug  *string
	Verified      bool
	Status        Status
	EmailVerified bool
	IssuedAt      time.Time
	ActivatedAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type PerformanceSummary struct {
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

type PublicListFilter struct {
	Query        *string
	CategorySlug *string
	Verified     *bool
	Limit        int
	Offset       int
}

type ProfileUpdate struct {
	UserID          uuid.UUID
	DisplayName     *string
	SetDisplayName  bool
	Bio             *string
	SetBio          bool
	CategorySlug    *string
	SetCategorySlug bool
	UpdatedAt       time.Time
}

type StatusUpdate struct {
	UserID      uuid.UUID
	Status      Status
	UpdatedAt   time.Time
	ActivatedAt *time.Time
}

type EarningSummary struct {
	TipsterUserID        uuid.UUID
	Currency             string
	TotalGross           float64
	PlatformFees         float64
	TotalEarned          float64
	AvailableBalance     float64
	PendingPayoutAmount  float64
	PaidAmount           float64
	ReversedAmount       float64
	AvailableEntries     int
	PendingPayoutEntries int
	PaidEntries          int
	ReversedEntries      int
}

type EarningEntry struct {
	ID                uuid.UUID
	TipsterUserID     uuid.UUID
	PurchaseID        uuid.UUID
	PurchaseRequestID *uuid.UUID
	BetslipID         uuid.UUID
	BetslipTitle      string
	BuyerUserID       uuid.UUID
	BuyerUsername     string
	GrossAmount       float64
	PlatformFeeAmount float64
	TipsterAmount     float64
	Currency          string
	Status            string
	EarnedAt          time.Time
	CreatedAt         time.Time
}

type Payout struct {
	ID            uuid.UUID
	TipsterUserID uuid.UUID
	Amount        float64
	Currency      string
	Status        string
	EarningCount  int
	PaidAt        *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
