package adminpayments

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/alvinmrema/odz-api/internal/features/purchases"
	"github.com/google/uuid"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type Service struct {
	store           Store
	purchaseService *purchases.Service
	now             func() time.Time
	newUUID         func() (uuid.UUID, error)
}

func NewService(store Store, purchaseService *purchases.Service) *Service {
	return &Service{
		store:           store,
		purchaseService: purchaseService,
		now:             time.Now,
		newUUID:         uuid.NewV7,
	}
}

func (s *Service) ListPurchaseRequests(ctx context.Context, filter ListPurchaseRequestsFilter) (PurchaseRequestListResponse, error) {
	filter.Limit = normalizeListLimit(filter.Limit)
	filter.Offset = normalizeListOffset(filter.Offset)

	records, total, err := s.store.ListPurchaseRequests(ctx, filter)
	if err != nil {
		return PurchaseRequestListResponse{}, err
	}

	response := PurchaseRequestListResponse{
		PurchaseRequests: make([]PurchaseRequestResponse, 0, len(records)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, record := range records {
		response.PurchaseRequests = append(response.PurchaseRequests, purchaseRequestResponse(record))
	}
	return response, nil
}

func (s *Service) GetPurchaseRequestByID(ctx context.Context, purchaseRequestID uuid.UUID) (PurchaseRequestResponse, error) {
	record, err := s.store.GetPurchaseRequestByID(ctx, purchaseRequestID)
	if err != nil {
		return PurchaseRequestResponse{}, err
	}
	return purchaseRequestResponse(*record), nil
}

func (s *Service) ReconcilePurchaseRequest(ctx context.Context, adminID, purchaseRequestID uuid.UUID, userAgent, ipAddress string) (ReconciliationResponse, error) {
	result, err := s.purchaseService.ReconcileByID(ctx, purchaseRequestID)
	if err != nil {
		if errors.Is(err, purchases.ErrNotFound) {
			return ReconciliationResponse{}, ErrNotFound
		}
		return ReconciliationResponse{}, err
	}

	record, err := s.store.GetPurchaseRequestByID(ctx, purchaseRequestID)
	if err != nil {
		return ReconciliationResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, "purchase_request.reconciled", &purchaseRequestID, map[string]any{
		"checked":   result.Checked,
		"confirmed": result.Confirmed,
		"failed":    result.Failed,
		"pending":   result.Pending,
		"errored":   result.Errored,
		"status":    record.Status,
	}, userAgent, ipAddress); err != nil {
		return ReconciliationResponse{}, err
	}

	return ReconciliationResponse{
		Checked:   result.Checked,
		Confirmed: result.Confirmed,
		Failed:    result.Failed,
		Pending:   result.Pending,
		Errored:   result.Errored,
		Request:   purchaseRequestResponse(*record),
	}, nil
}

func (s *Service) ListPurchases(ctx context.Context, filter ListPurchasesFilter) (PurchaseListResponse, error) {
	filter.Limit = normalizeListLimit(filter.Limit)
	filter.Offset = normalizeListOffset(filter.Offset)

	records, total, err := s.store.ListPurchases(ctx, filter)
	if err != nil {
		return PurchaseListResponse{}, err
	}

	response := PurchaseListResponse{
		Purchases: make([]PurchaseResponse, 0, len(records)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, record := range records {
		response.Purchases = append(response.Purchases, purchaseResponse(record))
	}
	return response, nil
}

func (s *Service) GetPurchaseByID(ctx context.Context, purchaseID uuid.UUID) (PurchaseResponse, error) {
	record, err := s.store.GetPurchaseByID(ctx, purchaseID)
	if err != nil {
		return PurchaseResponse{}, err
	}
	return purchaseResponse(*record), nil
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
	if strings.TrimSpace(userAgent) != "" {
		userAgentPtr = &userAgent
	}
	var ipAddressPtr *string
	if strings.TrimSpace(ipAddress) != "" {
		ipAddressPtr = &ipAddress
	}
	adminIDCopy := adminID

	return s.store.InsertAuditLog(ctx, AuditLog{
		ID:           id,
		AdminID:      &adminIDCopy,
		Action:       action,
		ResourceType: "purchase_request",
		ResourceID:   resourceID,
		Details:      serializedDetails,
		IPAddress:    ipAddressPtr,
		UserAgent:    userAgentPtr,
		CreatedAt:    s.now().UTC(),
	})
}

func purchaseRequestResponse(record PurchaseRequest) PurchaseRequestResponse {
	return PurchaseRequestResponse{
		ID:                     record.ID.String(),
		UserID:                 record.UserID.String(),
		Username:               record.Username,
		UserPhone:              record.UserPhone,
		UserEmail:              record.UserEmail,
		BetslipID:              record.BetslipID.String(),
		BetslipTitle:           record.BetslipTitle,
		PhoneNumber:            record.PhoneNumber,
		MNO:                    record.MNO,
		Amount:                 record.Amount,
		Currency:               record.Currency,
		Status:                 record.Status,
		Provider:               record.Provider,
		ProviderReference:      record.ProviderReference,
		ProviderTransactionID:  record.ProviderTransactionID,
		FailureReason:          record.FailureReason,
		RequestedAt:            record.RequestedAt.UTC().Format(time.RFC3339),
		ConfirmedAt:            formatOptionalTime(record.ConfirmedAt),
		FailedAt:               formatOptionalTime(record.FailedAt),
		ExpiresAt:              record.ExpiresAt.UTC().Format(time.RFC3339),
		LastReconciledAt:       formatOptionalTime(record.LastReconciledAt),
		ReconciliationAttempts: record.ReconciliationAttempts,
		ReconciliationError:    record.ReconciliationError,
		CreatedAt:              record.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:              record.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func purchaseResponse(record Purchase) PurchaseResponse {
	var purchaseRequestID *string
	if record.PurchaseRequestID != nil {
		value := record.PurchaseRequestID.String()
		purchaseRequestID = &value
	}
	return PurchaseResponse{
		ID:                record.ID.String(),
		UserID:            record.UserID.String(),
		Username:          record.Username,
		UserPhone:         record.UserPhone,
		UserEmail:         record.UserEmail,
		BetslipID:         record.BetslipID.String(),
		BetslipTitle:      record.BetslipTitle,
		PurchaseRequestID: purchaseRequestID,
		Amount:            record.Amount,
		PurchasedAt:       record.PurchasedAt.UTC().Format(time.RFC3339),
		CreatedAt:         record.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func formatOptionalTime(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.UTC().Format(time.RFC3339)
	return &formatted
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
