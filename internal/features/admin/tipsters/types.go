package admintipsters

import (
	"time"

	"github.com/google/uuid"
)

type TipsterStatus string

const (
	TipsterStatusIssued    TipsterStatus = "issued"
	TipsterStatusActive    TipsterStatus = "active"
	TipsterStatusSuspended TipsterStatus = "suspended"
	TipsterStatusRevoked   TipsterStatus = "revoked"
)

type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
)

type User struct {
	ID            uuid.UUID
	Username      string
	Phone         string
	Email         *string
	EmailVerified bool
	Status        UserStatus
}

type TipsterProfile struct {
	UserID       uuid.UUID
	DisplayName  string
	Bio          *string
	CategorySlug *string
	Verified     bool
	Status       TipsterStatus
	IssuedAt     time.Time
	ActivatedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	User         User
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
	TotalPurchases    int
	TotalRevenue      float64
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
	ID               uuid.UUID
	TipsterUserID    uuid.UUID
	Amount           float64
	Currency         string
	Status           string
	EarningCount     int
	CreatedByAdminID *uuid.UUID
	PaidByAdminID    *uuid.UUID
	PaidAt           *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CreatePayout struct {
	ID               uuid.UUID
	TipsterUserID    uuid.UUID
	CreatedByAdminID uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CreateProfile struct {
	UserID       uuid.UUID
	DisplayName  string
	Bio          *string
	CategorySlug *string
	Verified     bool
	Status       TipsterStatus
	IssuedAt     time.Time
	ActivatedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type StatusUpdate struct {
	UserID      uuid.UUID
	Status      TipsterStatus
	ActivatedAt *time.Time
	UpdatedAt   time.Time
}

type ListFilter struct {
	Query  *string
	Status *TipsterStatus
	Limit  int
	Offset int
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
