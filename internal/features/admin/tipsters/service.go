package admintipsters

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store   Store
	now     func() time.Time
	newUUID func() (uuid.UUID, error)
}

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func NewService(store Store) *Service {
	return &Service{
		store:   store,
		now:     time.Now,
		newUUID: uuid.NewV7,
	}
}

func (s *Service) Create(ctx context.Context, adminID uuid.UUID, req CreateTipsterRequest, userAgent, ipAddress string) (TipsterResponse, error) {
	userID, err := uuid.Parse(strings.TrimSpace(req.UserID))
	if err != nil {
		return TipsterResponse{}, ErrUserNotFound
	}

	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}
	if user.Status == UserStatusSuspended {
		return TipsterResponse{}, ErrUserSuspended
	}

	if _, err := s.store.GetByUserID(ctx, userID); err == nil {
		return TipsterResponse{}, ErrTipsterAlreadyExists
	} else if mapStoreError(err) != ErrNotFound {
		if mapped := mapStoreError(err); mapped != nil {
			return TipsterResponse{}, mapped
		}
	}

	now := s.now().UTC()
	profile := CreateProfile{
		UserID:       userID,
		DisplayName:  strings.TrimSpace(req.DisplayName),
		Bio:          trimmedNullable(req.Bio),
		CategorySlug: trimmedNullable(req.CategorySlug),
		Verified:     false,
		Status:       TipsterStatusIssued,
		IssuedAt:     now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.store.Insert(ctx, profile); err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	created, err := s.store.GetByUserID(ctx, userID)
	if err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	if err := s.recordAudit(ctx, adminID, "tipster.issued", &userID, map[string]any{
		"display_name": profile.DisplayName,
		"status":       string(profile.Status),
	}, userAgent, ipAddress); err != nil {
		return TipsterResponse{}, err
	}

	return s.tipsterResponse(ctx, *created)
}

func (s *Service) GetByUserID(ctx context.Context, userID uuid.UUID) (TipsterResponse, error) {
	profile, err := s.store.GetByUserID(ctx, userID)
	if err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	return s.tipsterResponse(ctx, *profile)
}

func (s *Service) List(ctx context.Context, query, status string, limit, offset int) (TipsterListResponse, error) {
	filter := ListFilter{}
	if trimmed := strings.TrimSpace(query); trimmed != "" {
		filter.Query = &trimmed
	}
	if trimmed := strings.TrimSpace(status); trimmed != "" {
		value := TipsterStatus(trimmed)
		filter.Status = &value
	}
	filter.Limit = normalizeListLimit(limit)
	filter.Offset = normalizeListOffset(offset)

	profiles, total, err := s.store.List(ctx, filter)
	if err != nil {
		return TipsterListResponse{}, err
	}

	response := TipsterListResponse{
		Tipsters: make([]TipsterResponse, 0, len(profiles)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, profile := range profiles {
		resolved, err := s.tipsterResponse(ctx, profile)
		if err != nil {
			return TipsterListResponse{}, err
		}
		response.Tipsters = append(response.Tipsters, resolved)
	}

	return response, nil
}

func (s *Service) UpdateStatus(ctx context.Context, adminID, userID uuid.UUID, req UpdateTipsterStatusRequest, userAgent, ipAddress string) (TipsterResponse, error) {
	profile, err := s.store.GetByUserID(ctx, userID)
	if err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	if req.Status == TipsterStatusActive && !profile.User.EmailVerified {
		return TipsterResponse{}, ErrEmailNotVerified
	}

	now := s.now().UTC()
	update := StatusUpdate{
		UserID:    userID,
		Status:    req.Status,
		UpdatedAt: now,
	}
	if req.Status == TipsterStatusActive && profile.ActivatedAt == nil {
		update.ActivatedAt = &now
	}

	if err := s.store.UpdateStatus(ctx, update); err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	updated, err := s.store.GetByUserID(ctx, userID)
	if err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	if err := s.recordAudit(ctx, adminID, "tipster.status_updated", &userID, map[string]any{
		"from_status": string(profile.Status),
		"to_status":   string(req.Status),
	}, userAgent, ipAddress); err != nil {
		return TipsterResponse{}, err
	}

	return s.tipsterResponse(ctx, *updated)
}

func (s *Service) Revoke(ctx context.Context, adminID, userID uuid.UUID, userAgent, ipAddress string) (TipsterResponse, error) {
	profile, err := s.store.GetByUserID(ctx, userID)
	if err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	update := StatusUpdate{
		UserID:    userID,
		Status:    TipsterStatusRevoked,
		UpdatedAt: s.now().UTC(),
	}
	if err := s.store.UpdateStatus(ctx, update); err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	updated, err := s.store.GetByUserID(ctx, userID)
	if err != nil {
		return TipsterResponse{}, mapStoreError(err)
	}

	if err := s.recordAudit(ctx, adminID, "tipster.revoked", &userID, map[string]any{
		"from_status": string(profile.Status),
		"to_status":   string(TipsterStatusRevoked),
	}, userAgent, ipAddress); err != nil {
		return TipsterResponse{}, err
	}

	return s.tipsterResponse(ctx, *updated)
}

func (s *Service) GetEarningSummary(ctx context.Context, userID uuid.UUID) (EarningSummaryResponse, error) {
	if _, err := s.store.GetByUserID(ctx, userID); err != nil {
		return EarningSummaryResponse{}, mapStoreError(err)
	}
	summary, err := s.store.GetEarningSummaryByUserID(ctx, userID)
	if err != nil {
		return EarningSummaryResponse{}, err
	}
	return earningSummaryResponse(*summary), nil
}

func (s *Service) ListEarnings(ctx context.Context, userID uuid.UUID, limit, offset int) (EarningListResponse, error) {
	if _, err := s.store.GetByUserID(ctx, userID); err != nil {
		return EarningListResponse{}, mapStoreError(err)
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

func (s *Service) CreatePayout(ctx context.Context, adminID, userID uuid.UUID, userAgent, ipAddress string) (PayoutResponse, error) {
	if _, err := s.store.GetByUserID(ctx, userID); err != nil {
		return PayoutResponse{}, mapStoreError(err)
	}

	now := s.now().UTC()
	payoutID, err := s.newUUID()
	if err != nil {
		return PayoutResponse{}, err
	}

	payout, err := s.store.CreatePayout(ctx, CreatePayout{
		ID:               payoutID,
		TipsterUserID:    userID,
		CreatedByAdminID: adminID,
		CreatedAt:        now,
		UpdatedAt:        now,
	})
	if err != nil {
		return PayoutResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "tipster_payout.created", &payout.ID, map[string]any{
		"tipster_user_id": payout.TipsterUserID,
		"amount":          payout.Amount,
		"currency":        payout.Currency,
		"earning_count":   payout.EarningCount,
	}, userAgent, ipAddress); err != nil {
		return PayoutResponse{}, err
	}

	return payoutResponse(*payout), nil
}

func (s *Service) ListPayouts(ctx context.Context, userID uuid.UUID, limit, offset int) (PayoutListResponse, error) {
	if _, err := s.store.GetByUserID(ctx, userID); err != nil {
		return PayoutListResponse{}, mapStoreError(err)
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

func (s *Service) MarkPayoutPaid(ctx context.Context, adminID, payoutID uuid.UUID, userAgent, ipAddress string) (PayoutResponse, error) {
	payout, err := s.store.MarkPayoutPaid(ctx, payoutID, adminID, s.now().UTC())
	if err != nil {
		return PayoutResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "tipster_payout.paid", &payout.ID, map[string]any{
		"tipster_user_id": payout.TipsterUserID,
		"amount":          payout.Amount,
		"currency":        payout.Currency,
		"earning_count":   payout.EarningCount,
	}, userAgent, ipAddress); err != nil {
		return PayoutResponse{}, err
	}

	return payoutResponse(*payout), nil
}

func (s *Service) CancelPayout(ctx context.Context, adminID, payoutID uuid.UUID, userAgent, ipAddress string) (PayoutResponse, error) {
	payout, err := s.store.CancelPayout(ctx, payoutID, s.now().UTC())
	if err != nil {
		return PayoutResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "tipster_payout.cancelled", &payout.ID, map[string]any{
		"tipster_user_id": payout.TipsterUserID,
		"amount":          payout.Amount,
		"currency":        payout.Currency,
		"earning_count":   payout.EarningCount,
	}, userAgent, ipAddress); err != nil {
		return PayoutResponse{}, err
	}

	return payoutResponse(*payout), nil
}

func (s *Service) recordAudit(ctx context.Context, adminID uuid.UUID, action string, resourceID *uuid.UUID, details map[string]any, userAgent, ipAddress string) error {
	id, err := s.newUUID()
	if err != nil {
		return err
	}

	var serializedDetails *string
	if details != nil {
		payload, err := json.Marshal(details)
		if err != nil {
			return err
		}
		value := string(payload)
		serializedDetails = &value
	}

	var userAgentPtr *string
	if userAgent != "" {
		userAgentPtr = &userAgent
	}

	var ipAddressPtr *string
	if ipAddress != "" {
		ipAddressPtr = &ipAddress
	}

	adminIDCopy := adminID

	return s.store.InsertAuditLog(ctx, AuditLog{
		ID:           id,
		AdminID:      &adminIDCopy,
		Action:       action,
		ResourceType: "tipster_profile",
		ResourceID:   resourceID,
		Details:      serializedDetails,
		IPAddress:    ipAddressPtr,
		UserAgent:    userAgentPtr,
		CreatedAt:    s.now().UTC(),
	})
}

func mapStoreError(err error) error {
	switch err {
	case nil:
		return nil
	default:
		return err
	}
}

func trimmedNullable(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func (s *Service) tipsterResponse(ctx context.Context, profile TipsterProfile) (TipsterResponse, error) {
	performance, err := s.store.GetPerformanceByUserID(ctx, profile.UserID)
	if err != nil {
		return TipsterResponse{}, err
	}

	var activatedAt *string
	if profile.ActivatedAt != nil {
		value := profile.ActivatedAt.UTC().Format(time.RFC3339)
		activatedAt = &value
	}

	return TipsterResponse{
		UserID:       profile.UserID.String(),
		DisplayName:  profile.DisplayName,
		Bio:          profile.Bio,
		CategorySlug: profile.CategorySlug,
		Verified:     profile.Verified,
		Status:       string(profile.Status),
		IssuedAt:     profile.IssuedAt.UTC().Format(time.RFC3339),
		ActivatedAt:  activatedAt,
		User: UserSummary{
			ID:            profile.User.ID.String(),
			Username:      profile.User.Username,
			Phone:         profile.User.Phone,
			Email:         profile.User.Email,
			EmailVerified: profile.User.EmailVerified,
			Status:        string(profile.User.Status),
		},
		Performance: performanceResponse(*performance),
	}, nil
}

func performanceResponse(performance PerformanceSummary) PerformanceResponse {
	return PerformanceResponse{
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
		TotalPurchases:    performance.TotalPurchases,
		TotalRevenue:      performance.TotalRevenue,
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
	var createdByAdminID *string
	if payout.CreatedByAdminID != nil {
		value := payout.CreatedByAdminID.String()
		createdByAdminID = &value
	}
	var paidByAdminID *string
	if payout.PaidByAdminID != nil {
		value := payout.PaidByAdminID.String()
		paidByAdminID = &value
	}
	var paidAt *string
	if payout.PaidAt != nil {
		value := payout.PaidAt.UTC().Format(time.RFC3339)
		paidAt = &value
	}
	return PayoutResponse{
		ID:               payout.ID.String(),
		TipsterUserID:    payout.TipsterUserID.String(),
		Amount:           payout.Amount,
		Currency:         payout.Currency,
		Status:           payout.Status,
		EarningCount:     payout.EarningCount,
		CreatedByAdminID: createdByAdminID,
		PaidByAdminID:    paidByAdminID,
		PaidAt:           paidAt,
		CreatedAt:        payout.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        payout.UpdatedAt.UTC().Format(time.RFC3339),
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
