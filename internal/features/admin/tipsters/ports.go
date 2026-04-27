package admintipsters

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Store interface {
	GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) (*TipsterProfile, error)
	GetPerformanceByUserID(ctx context.Context, userID uuid.UUID) (*PerformanceSummary, error)
	GetEarningSummaryByUserID(ctx context.Context, userID uuid.UUID) (*EarningSummary, error)
	ListEarningsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]EarningEntry, int, error)
	CreatePayout(ctx context.Context, payout CreatePayout) (*Payout, error)
	GetPayoutByID(ctx context.Context, payoutID uuid.UUID) (*Payout, error)
	ListPayoutsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Payout, int, error)
	MarkPayoutPaid(ctx context.Context, payoutID, adminID uuid.UUID, paidAt time.Time) (*Payout, error)
	CancelPayout(ctx context.Context, payoutID uuid.UUID, cancelledAt time.Time) (*Payout, error)
	List(ctx context.Context, filter ListFilter) ([]TipsterProfile, int, error)
	Insert(ctx context.Context, profile CreateProfile) error
	UpdateStatus(ctx context.Context, update StatusUpdate) error
	InsertAuditLog(ctx context.Context, auditLog AuditLog) error
}
