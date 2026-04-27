package adminfinance

import (
	"context"
)

const (
	defaultTopTipstersLimit = 10
	maxTopTipstersLimit     = 100
)

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) GetSummary(ctx context.Context, filter DateRangeFilter) (SummaryResponse, error) {
	summary, err := s.store.GetSummary(ctx, filter)
	if err != nil {
		return SummaryResponse{}, err
	}
	return summaryResponse(*summary), nil
}

func (s *Service) ListTopTipsters(ctx context.Context, filter TopTipstersFilter) (TopTipstersResponse, error) {
	filter.Limit = normalizeTopTipstersLimit(filter.Limit)
	tipsters, err := s.store.ListTopTipsters(ctx, filter)
	if err != nil {
		return TopTipstersResponse{}, err
	}

	response := TopTipstersResponse{
		Tipsters: make([]TopTipsterResponse, 0, len(tipsters)),
		Limit:    filter.Limit,
	}
	for _, tipster := range tipsters {
		response.Tipsters = append(response.Tipsters, topTipsterResponse(tipster))
	}
	return response, nil
}

func summaryResponse(summary Summary) SummaryResponse {
	return SummaryResponse{
		GrossSales:          summary.GrossSales,
		PlatformFees:        summary.PlatformFees,
		TipsterEarnings:     summary.TipsterEarnings,
		AvailableBalance:    summary.AvailableBalance,
		PendingPayoutAmount: summary.PendingPayoutAmount,
		PaidPayoutAmount:    summary.PaidPayoutAmount,
		ReversedAmount:      summary.ReversedAmount,
		PurchaseCount:       summary.PurchaseCount,
		EarningEntryCount:   summary.EarningEntryCount,
		PendingPayoutCount:  summary.PendingPayoutCount,
		PaidPayoutCount:     summary.PaidPayoutCount,
	}
}

func topTipsterResponse(tipster TopTipster) TopTipsterResponse {
	return TopTipsterResponse{
		TipsterUserID:       tipster.TipsterUserID.String(),
		DisplayName:         tipster.DisplayName,
		Username:            tipster.Username,
		GrossSales:          tipster.GrossSales,
		PlatformFees:        tipster.PlatformFees,
		TipsterEarnings:     tipster.TipsterEarnings,
		PurchaseCount:       tipster.PurchaseCount,
		SettledBetslips:     tipster.SettledBetslips,
		WonBetslips:         tipster.WonBetslips,
		LostBetslips:        tipster.LostBetslips,
		VoidBetslips:        tipster.VoidBetslips,
		BetslipWinRate:      tipster.BetslipWinRate,
		AvailableBalance:    tipster.AvailableBalance,
		PendingPayoutAmount: tipster.PendingPayoutAmount,
		PaidAmount:          tipster.PaidAmount,
	}
}

func normalizeTopTipstersLimit(limit int) int {
	if limit <= 0 {
		return defaultTopTipstersLimit
	}
	if limit > maxTopTipstersLimit {
		return maxTopTipstersLimit
	}
	return limit
}
