package adminfinance

import "context"

type Store interface {
	GetSummary(ctx context.Context, filter DateRangeFilter) (*Summary, error)
	ListTopTipsters(ctx context.Context, filter TopTipstersFilter) ([]TopTipster, error)
}
