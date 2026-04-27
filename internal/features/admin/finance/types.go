package adminfinance

import (
	"time"

	"github.com/google/uuid"
)

type DateRangeFilter struct {
	From *time.Time
	To   *time.Time
}

type TopTipstersFilter struct {
	DateRangeFilter
	Limit int
}

type Summary struct {
	GrossSales          float64
	PlatformFees        float64
	TipsterEarnings     float64
	AvailableBalance    float64
	PendingPayoutAmount float64
	PaidPayoutAmount    float64
	ReversedAmount      float64
	PurchaseCount       int
	EarningEntryCount   int
	PendingPayoutCount  int
	PaidPayoutCount     int
}

type TopTipster struct {
	TipsterUserID       uuid.UUID
	DisplayName         string
	Username            string
	GrossSales          float64
	PlatformFees        float64
	TipsterEarnings     float64
	PurchaseCount       int
	SettledBetslips     int
	WonBetslips         int
	LostBetslips        int
	VoidBetslips        int
	BetslipWinRate      float64
	AvailableBalance    float64
	PendingPayoutAmount float64
	PaidAmount          float64
}
