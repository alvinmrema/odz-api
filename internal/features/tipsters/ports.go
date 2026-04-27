package tipsters

import (
	"context"

	"github.com/google/uuid"
)

type Store interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*Profile, error)
	GetPublicByUserID(ctx context.Context, userID uuid.UUID) (*Profile, error)
	ListPublic(ctx context.Context, filter PublicListFilter) ([]Profile, int, error)
	GetPerformanceByUserID(ctx context.Context, userID uuid.UUID) (*PerformanceSummary, error)
	GetEarningSummaryByUserID(ctx context.Context, userID uuid.UUID) (*EarningSummary, error)
	ListEarningsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]EarningEntry, int, error)
	ListPayoutsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Payout, int, error)
	UpdateProfile(ctx context.Context, update ProfileUpdate) error
	UpdateStatus(ctx context.Context, update StatusUpdate) error
}
