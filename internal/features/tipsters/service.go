package tipsters

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store Store
	now   func() time.Time
}

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func NewService(store Store) *Service {
	return &Service{
		store: store,
		now:   time.Now,
	}
}

func (s *Service) RequireActiveTipster(ctx context.Context, userID uuid.UUID) (*Profile, error) {
	profile, err := s.store.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !profile.EmailVerified {
		return nil, ErrEmailNotVerified
	}
	if profile.Status != StatusActive {
		return nil, ErrInactiveTipster
	}

	return profile, nil
}

func (s *Service) ListPublic(ctx context.Context, query PublicListQuery) (PublicProfileListResponse, error) {
	filter := PublicListFilter{
		Limit:  normalizeListLimit(query.Limit),
		Offset: normalizeListOffset(query.Offset),
	}
	if trimmed := strings.TrimSpace(query.Q); trimmed != "" {
		filter.Query = &trimmed
	}
	if trimmed := strings.TrimSpace(query.CategorySlug); trimmed != "" {
		filter.CategorySlug = &trimmed
	}
	if query.Verified != nil {
		filter.Verified = query.Verified
	}

	profiles, total, err := s.store.ListPublic(ctx, filter)
	if err != nil {
		return PublicProfileListResponse{}, err
	}

	response := PublicProfileListResponse{
		Tipsters: make([]PublicProfileResponse, 0, len(profiles)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, profile := range profiles {
		performance, err := s.store.GetPerformanceByUserID(ctx, profile.UserID)
		if err != nil {
			return PublicProfileListResponse{}, err
		}
		response.Tipsters = append(response.Tipsters, publicProfileResponse(profile, *performance))
	}

	return response, nil
}

func (s *Service) GetPublicByUserID(ctx context.Context, userID uuid.UUID) (PublicProfileResponse, error) {
	profile, err := s.store.GetPublicByUserID(ctx, userID)
	if err != nil {
		return PublicProfileResponse{}, err
	}

	performance, err := s.store.GetPerformanceByUserID(ctx, userID)
	if err != nil {
		return PublicProfileResponse{}, err
	}

	return publicProfileResponse(*profile, *performance), nil
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (ProfileResponse, error) {
	profile, err := s.RequireActiveTipster(ctx, userID)
	if err != nil {
		return ProfileResponse{}, err
	}

	performance, err := s.store.GetPerformanceByUserID(ctx, userID)
	if err != nil {
		return ProfileResponse{}, err
	}

	return profileResponse(*profile, *performance), nil
}

func (s *Service) UpdateMe(ctx context.Context, userID uuid.UUID, req UpdateMeRequest) (ProfileResponse, error) {
	update := ProfileUpdate{
		UserID:    userID,
		UpdatedAt: s.now().UTC(),
	}

	if req.DisplayName != nil {
		displayName := strings.TrimSpace(*req.DisplayName)
		update.SetDisplayName = true
		update.DisplayName = &displayName
	}
	if req.Bio != nil {
		update.SetBio = true
		bio := strings.TrimSpace(*req.Bio)
		if bio != "" {
			update.Bio = &bio
		}
	}
	if req.CategorySlug != nil {
		update.SetCategorySlug = true
		categorySlug := strings.TrimSpace(*req.CategorySlug)
		if categorySlug != "" {
			update.CategorySlug = &categorySlug
		}
	}

	if !update.SetDisplayName && !update.SetBio && !update.SetCategorySlug {
		return ProfileResponse{}, ErrNoFieldsToUpdate
	}
	if update.SetDisplayName && (update.DisplayName == nil || *update.DisplayName == "") {
		return ProfileResponse{}, ErrNoFieldsToUpdate
	}

	profile, err := s.RequireActiveTipster(ctx, userID)
	if err != nil {
		return ProfileResponse{}, err
	}

	if err := s.store.UpdateProfile(ctx, update); err != nil {
		return ProfileResponse{}, err
	}

	updatedProfile, err := s.RequireActiveTipster(ctx, profile.UserID)
	if err != nil {
		return ProfileResponse{}, err
	}

	performance, err := s.store.GetPerformanceByUserID(ctx, updatedProfile.UserID)
	if err != nil {
		return ProfileResponse{}, err
	}

	return profileResponse(*updatedProfile, *performance), nil
}

func (s *Service) StepDown(ctx context.Context, userID uuid.UUID) (ProfileResponse, error) {
	profile, err := s.RequireActiveTipster(ctx, userID)
	if err != nil {
		return ProfileResponse{}, err
	}

	update := StatusUpdate{
		UserID:    userID,
		Status:    StatusRevoked,
		UpdatedAt: s.now().UTC(),
	}
	if err := s.store.UpdateStatus(ctx, update); err != nil {
		return ProfileResponse{}, err
	}

	updatedProfile, err := s.store.GetByUserID(ctx, profile.UserID)
	if err != nil {
		return ProfileResponse{}, err
	}

	performance, err := s.store.GetPerformanceByUserID(ctx, updatedProfile.UserID)
	if err != nil {
		return ProfileResponse{}, err
	}

	return profileResponse(*updatedProfile, *performance), nil
}

func (s *Service) GetMyEarningSummary(ctx context.Context, userID uuid.UUID) (EarningSummaryResponse, error) {
	if _, err := s.RequireActiveTipster(ctx, userID); err != nil {
		return EarningSummaryResponse{}, err
	}

	summary, err := s.store.GetEarningSummaryByUserID(ctx, userID)
	if err != nil {
		return EarningSummaryResponse{}, err
	}
	return earningSummaryResponse(*summary), nil
}

func (s *Service) ListMyEarnings(ctx context.Context, userID uuid.UUID, limit, offset int) (EarningListResponse, error) {
	if _, err := s.RequireActiveTipster(ctx, userID); err != nil {
		return EarningListResponse{}, err
	}

	limit = normalizeListLimit(limit)
	offset = normalizeListOffset(offset)
	entries, total, err := s.store.ListEarningsByUserID(ctx, userID, limit, offset)
	if err != nil {
		return EarningListResponse{}, err
	}

	response := EarningListResponse{
		Earnings: make([]EarningEntryResponse, 0, len(entries)),
		Pagination: Pagination{
			Total:  total,
			Limit:  limit,
			Offset: offset,
		},
	}
	for _, entry := range entries {
		response.Earnings = append(response.Earnings, earningEntryResponse(entry))
	}
	return response, nil
}

func (s *Service) ListMyPayouts(ctx context.Context, userID uuid.UUID, limit, offset int) (PayoutListResponse, error) {
	if _, err := s.RequireActiveTipster(ctx, userID); err != nil {
		return PayoutListResponse{}, err
	}

	limit = normalizeListLimit(limit)
	offset = normalizeListOffset(offset)
	payouts, total, err := s.store.ListPayoutsByUserID(ctx, userID, limit, offset)
	if err != nil {
		return PayoutListResponse{}, err
	}

	response := PayoutListResponse{
		Payouts: make([]PayoutResponse, 0, len(payouts)),
		Pagination: Pagination{
			Total:  total,
			Limit:  limit,
			Offset: offset,
		},
	}
	for _, payout := range payouts {
		response.Payouts = append(response.Payouts, payoutResponse(payout))
	}
	return response, nil
}

func profileResponse(profile Profile, performance PerformanceSummary) ProfileResponse {
	return ProfileResponse{
		UserID:        profile.UserID.String(),
		DisplayName:   profile.DisplayName,
		Bio:           profile.Bio,
		CategorySlug:  profile.CategorySlug,
		Verified:      profile.Verified,
		Status:        string(profile.Status),
		EmailVerified: profile.EmailVerified,
		Performance: PerformanceResponse{
			PublishedBetslips: performance.PublishedBetslips,
			SettledBetslips:   performance.SettledBetslips,
			WonBetslips:       performance.WonBetslips,
			LostBetslips:      performance.LostBetslips,
			VoidBetslips:      performance.VoidBetslips,
			BetslipWinRate:    performance.BetslipWinRate,
			AverageOdds:       performance.AverageOdds,
			RecentForm:        performance.RecentForm,
			SettledLegs:       performance.SettledLegs,
			WonLegs:           performance.WonLegs,
			LostLegs:          performance.LostLegs,
			VoidLegs:          performance.VoidLegs,
			LegWinRate:        performance.LegWinRate,
		},
	}
}

func publicProfileResponse(profile Profile, performance PerformanceSummary) PublicProfileResponse {
	return PublicProfileResponse{
		UserID:       profile.UserID.String(),
		DisplayName:  profile.DisplayName,
		Bio:          profile.Bio,
		CategorySlug: profile.CategorySlug,
		Verified:     profile.Verified,
		Performance: PerformanceResponse{
			PublishedBetslips: performance.PublishedBetslips,
			SettledBetslips:   performance.SettledBetslips,
			WonBetslips:       performance.WonBetslips,
			LostBetslips:      performance.LostBetslips,
			VoidBetslips:      performance.VoidBetslips,
			BetslipWinRate:    performance.BetslipWinRate,
			AverageOdds:       performance.AverageOdds,
			RecentForm:        performance.RecentForm,
			SettledLegs:       performance.SettledLegs,
			WonLegs:           performance.WonLegs,
			LostLegs:          performance.LostLegs,
			VoidLegs:          performance.VoidLegs,
			LegWinRate:        performance.LegWinRate,
		},
	}
}

func earningSummaryResponse(summary EarningSummary) EarningSummaryResponse {
	return EarningSummaryResponse{
		TipsterUserID:        summary.TipsterUserID.String(),
		Currency:             summary.Currency,
		TotalGross:           summary.TotalGross,
		PlatformFees:         summary.PlatformFees,
		TotalEarned:          summary.TotalEarned,
		AvailableBalance:     summary.AvailableBalance,
		PendingPayoutAmount:  summary.PendingPayoutAmount,
		PaidAmount:           summary.PaidAmount,
		ReversedAmount:       summary.ReversedAmount,
		AvailableEntries:     summary.AvailableEntries,
		PendingPayoutEntries: summary.PendingPayoutEntries,
		PaidEntries:          summary.PaidEntries,
		ReversedEntries:      summary.ReversedEntries,
	}
}

func earningEntryResponse(entry EarningEntry) EarningEntryResponse {
	var purchaseRequestID *string
	if entry.PurchaseRequestID != nil {
		value := entry.PurchaseRequestID.String()
		purchaseRequestID = &value
	}
	return EarningEntryResponse{
		ID:                entry.ID.String(),
		TipsterUserID:     entry.TipsterUserID.String(),
		PurchaseID:        entry.PurchaseID.String(),
		PurchaseRequestID: purchaseRequestID,
		BetslipID:         entry.BetslipID.String(),
		BetslipTitle:      entry.BetslipTitle,
		BuyerUserID:       entry.BuyerUserID.String(),
		BuyerUsername:     entry.BuyerUsername,
		GrossAmount:       entry.GrossAmount,
		PlatformFeeAmount: entry.PlatformFeeAmount,
		TipsterAmount:     entry.TipsterAmount,
		Currency:          entry.Currency,
		Status:            entry.Status,
		EarnedAt:          entry.EarnedAt.UTC().Format(time.RFC3339),
		CreatedAt:         entry.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func payoutResponse(payout Payout) PayoutResponse {
	var paidAt *string
	if payout.PaidAt != nil {
		value := payout.PaidAt.UTC().Format(time.RFC3339)
		paidAt = &value
	}
	return PayoutResponse{
		ID:            payout.ID.String(),
		TipsterUserID: payout.TipsterUserID.String(),
		Amount:        payout.Amount,
		Currency:      payout.Currency,
		Status:        payout.Status,
		EarningCount:  payout.EarningCount,
		PaidAt:        paidAt,
		CreatedAt:     payout.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     payout.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func normalizeListLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	if limit > maxListLimit {
		return maxListLimit
	}
	return limit
}

func normalizeListOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}
