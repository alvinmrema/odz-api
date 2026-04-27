package purchases

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultListLimit                = 20
	maxListLimit                    = 100
	defaultReconciliationLimit      = 50
	defaultReconciliationStaleAfter = time.Minute
)

type Service struct {
	store                       Store
	provider                    Provider
	now                         func() time.Time
	newUUID                     func() (uuid.UUID, error)
	providerID                  string
	currency                    string
	requestTTL                  time.Duration
	callbackBaseURL             string
	temboWebhookVerificationKey string
	platformCommissionBPS       int
}

func NewService(store Store, provider Provider, providerID, currency string, requestTTL time.Duration, callbackBaseURL, temboWebhookVerificationKey string, platformCommissionBPS int) *Service {
	return &Service{
		store:                       store,
		provider:                    provider,
		now:                         time.Now,
		newUUID:                     uuid.NewV7,
		providerID:                  providerID,
		currency:                    currency,
		requestTTL:                  requestTTL,
		callbackBaseURL:             strings.TrimRight(callbackBaseURL, "/"),
		temboWebhookVerificationKey: temboWebhookVerificationKey,
		platformCommissionBPS:       platformCommissionBPS,
	}
}

func (s *Service) Create(ctx context.Context, userID, betslipID uuid.UUID, req CreatePurchaseRequestRequest) (PurchaseRequestResponse, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return PurchaseRequestResponse{}, err
	}
	if user.Status == UserStatusSuspended {
		return PurchaseRequestResponse{}, ErrSuspendedUser
	}

	betslip, err := s.store.GetPurchasableBetslipByID(ctx, betslipID, s.now().UTC())
	if err != nil {
		return PurchaseRequestResponse{}, err
	}
	if !betslip.ExpiresAt.After(s.now().UTC()) {
		return PurchaseRequestResponse{}, ErrBetslipExpired
	}

	purchased, err := s.store.HasSuccessfulPurchase(ctx, userID, betslipID)
	if err != nil {
		return PurchaseRequestResponse{}, err
	}
	if purchased {
		return PurchaseRequestResponse{}, ErrAlreadyPurchased
	}

	id, err := s.newUUID()
	if err != nil {
		return PurchaseRequestResponse{}, err
	}

	now := s.now().UTC()
	record := CreatePurchaseRequest{
		ID:                id,
		UserID:            userID,
		BetslipID:         betslip.ID,
		PhoneNumber:       strings.TrimSpace(req.PhoneNumber),
		MNO:               req.MNO,
		Amount:            betslip.StakePrice,
		Currency:          s.currency,
		Status:            StatusCreated,
		Provider:          s.providerID,
		ProviderReference: fmt.Sprintf("pr_%s", id.String()),
		RequestedAt:       now,
		ExpiresAt:         now.Add(s.requestTTL),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.store.InsertPurchaseRequest(ctx, record); err != nil {
		return PurchaseRequestResponse{}, err
	}

	result, err := s.provider.InitiateCollection(ctx, CollectionInitiation{
		PurchaseRequestID: record.ID,
		ProviderReference: record.ProviderReference,
		PhoneNumber:       record.PhoneNumber,
		MNO:               record.MNO,
		Amount:            record.Amount,
		Currency:          record.Currency,
		RequestedAt:       record.RequestedAt,
		CallbackURL:       s.callbackBaseURL + "/api/v1/payment-callbacks/tembo",
	})
	if err != nil {
		if updateErr := s.store.MarkPurchaseRequestFailed(ctx, record.ID, StatusFailed, err.Error(), now); updateErr != nil {
			return PurchaseRequestResponse{}, updateErr
		}
		return PurchaseRequestResponse{}, err
	}

	if err := s.store.MarkPurchaseRequestInitiated(ctx, record.ID, result.ProviderTransactionID, result.Status, now); err != nil {
		return PurchaseRequestResponse{}, err
	}

	return purchaseRequestResponse(PurchaseRequest{
		ID:                    record.ID,
		UserID:                record.UserID,
		BetslipID:             record.BetslipID,
		PhoneNumber:           record.PhoneNumber,
		MNO:                   record.MNO,
		Amount:                record.Amount,
		Currency:              record.Currency,
		Status:                result.Status,
		Provider:              record.Provider,
		ProviderReference:     record.ProviderReference,
		ProviderTransactionID: &result.ProviderTransactionID,
		RequestedAt:           record.RequestedAt,
		ExpiresAt:             record.ExpiresAt,
		CreatedAt:             record.CreatedAt,
		UpdatedAt:             now,
	}), nil
}

func (s *Service) GetByID(ctx context.Context, userID, purchaseRequestID uuid.UUID) (PurchaseRequestResponse, error) {
	record, err := s.store.GetPurchaseRequestByIDForUser(ctx, purchaseRequestID, userID)
	if err != nil {
		return PurchaseRequestResponse{}, err
	}

	return purchaseRequestResponse(*record), nil
}

func (s *Service) ListMine(ctx context.Context, userID uuid.UUID, status string, limit, offset int) (PurchaseRequestListResponse, error) {
	filter := ListFilter{
		Limit:  normalizeListLimit(limit),
		Offset: normalizeListOffset(offset),
	}
	if trimmed := strings.TrimSpace(status); trimmed != "" {
		value := Status(trimmed)
		switch value {
		case StatusCreated, StatusPendingProvider, StatusPendingCustomer, StatusConfirmed, StatusFailed, StatusExpired, StatusCancelled:
			filter.Status = &value
		default:
			return PurchaseRequestListResponse{}, ErrInvalidFilter
		}
	}

	records, total, err := s.store.ListPurchaseRequestsByUserID(ctx, userID, filter)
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

func (s *Service) GetPurchaseByID(ctx context.Context, userID, purchaseID uuid.UUID) (PurchaseResponse, error) {
	record, err := s.store.GetPurchaseByIDForUser(ctx, purchaseID, userID)
	if err != nil {
		return PurchaseResponse{}, err
	}

	return purchaseResponse(*record, s.now().UTC()), nil
}

func (s *Service) ListPurchases(ctx context.Context, userID uuid.UUID, limit, offset int) (PurchaseListResponse, error) {
	limit = normalizeListLimit(limit)
	offset = normalizeListOffset(offset)

	records, total, err := s.store.ListPurchasesByUserID(ctx, userID, limit, offset)
	if err != nil {
		return PurchaseListResponse{}, err
	}

	response := PurchaseListResponse{
		Purchases: make([]PurchaseResponse, 0, len(records)),
		Pagination: Pagination{
			Total:  total,
			Limit:  limit,
			Offset: offset,
		},
	}
	now := s.now().UTC()
	for _, record := range records {
		response.Purchases = append(response.Purchases, purchaseResponse(record, now))
	}

	return response, nil
}

func (s *Service) GetPurchasedBetslipByID(ctx context.Context, userID, betslipID uuid.UUID) (PurchasedBetslipResponse, error) {
	record, err := s.store.GetPurchasedBetslipByIDForUser(ctx, betslipID, userID)
	if err != nil {
		return PurchasedBetslipResponse{}, err
	}

	return purchasedBetslipResponse(*record, s.now().UTC()), nil
}

func (s *Service) ListPurchasedBetslips(ctx context.Context, userID uuid.UUID, limit, offset int) (PurchasedBetslipListResponse, error) {
	limit = normalizeListLimit(limit)
	offset = normalizeListOffset(offset)

	records, total, err := s.store.ListPurchasedBetslipsByUserID(ctx, userID, limit, offset)
	if err != nil {
		return PurchasedBetslipListResponse{}, err
	}

	response := PurchasedBetslipListResponse{
		Betslips: make([]PurchasedBetslipResponse, 0, len(records)),
		Pagination: Pagination{
			Total:  total,
			Limit:  limit,
			Offset: offset,
		},
	}
	now := s.now().UTC()
	for _, record := range records {
		response.Betslips = append(response.Betslips, purchasedBetslipResponse(record, now))
	}

	return response, nil
}

func purchaseRequestResponse(record PurchaseRequest) PurchaseRequestResponse {
	var confirmedAt *string
	if record.ConfirmedAt != nil {
		value := record.ConfirmedAt.UTC().Format(time.RFC3339)
		confirmedAt = &value
	}
	var failedAt *string
	if record.FailedAt != nil {
		value := record.FailedAt.UTC().Format(time.RFC3339)
		failedAt = &value
	}

	return PurchaseRequestResponse{
		ID:                    record.ID.String(),
		UserID:                record.UserID.String(),
		BetslipID:             record.BetslipID.String(),
		PhoneNumber:           record.PhoneNumber,
		MNO:                   string(record.MNO),
		Amount:                record.Amount,
		Currency:              record.Currency,
		Status:                string(record.Status),
		Provider:              record.Provider,
		ProviderReference:     record.ProviderReference,
		ProviderTransactionID: record.ProviderTransactionID,
		FailureReason:         record.FailureReason,
		RequestedAt:           record.RequestedAt.UTC().Format(time.RFC3339),
		ConfirmedAt:           confirmedAt,
		FailedAt:              failedAt,
		ExpiresAt:             record.ExpiresAt.UTC().Format(time.RFC3339),
		CreatedAt:             record.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:             record.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func purchaseResponse(record Purchase, now time.Time) PurchaseResponse {
	var purchaseRequestID *string
	if record.PurchaseRequestID != nil {
		value := record.PurchaseRequestID.String()
		purchaseRequestID = &value
	}

	return PurchaseResponse{
		ID:                record.ID.String(),
		UserID:            record.UserID.String(),
		BetslipID:         record.BetslipID.String(),
		PurchaseRequestID: purchaseRequestID,
		Amount:            record.Amount,
		PurchasedAt:       record.PurchasedAt.UTC().Format(time.RFC3339),
		CreatedAt:         record.CreatedAt.UTC().Format(time.RFC3339),
		Betslip:           purchasedBetslipResponse(record.Betslip, now),
	}
}

func purchasedBetslipResponse(record PurchasedBetslip, now time.Time) PurchasedBetslipResponse {
	var publishedAt *string
	if record.PublishedAt != nil {
		value := record.PublishedAt.UTC().Format(time.RFC3339)
		publishedAt = &value
	}

	response := PurchasedBetslipResponse{
		ID:                 record.ID.String(),
		Title:              record.Title,
		Description:        record.Description,
		TotalOdds:          record.TotalOdds,
		StakePrice:         record.StakePrice,
		RiskLevel:          record.RiskLevel,
		Sport:              record.Sport,
		ExpiresAt:          record.ExpiresAt.UTC().Format(time.RFC3339),
		PublishedAt:        publishedAt,
		IsExpired:          !record.ExpiresAt.After(now),
		TipsterUserID:      record.TipsterUserID.String(),
		TipsterDisplayName: record.TipsterDisplayName,
		BookmakerID:        record.BookmakerID.String(),
		BookmakerName:      record.BookmakerName,
		BookmakerCode:      record.BookmakerCode,
		Legs:               make([]PurchasedLegResponse, 0, len(record.Legs)),
	}
	for _, leg := range record.Legs {
		var eventStartsAt *string
		if leg.EventStartsAt != nil {
			value := leg.EventStartsAt.UTC().Format(time.RFC3339)
			eventStartsAt = &value
		}
		response.Legs = append(response.Legs, PurchasedLegResponse{
			ID:            leg.ID.String(),
			BetslipID:     leg.BetslipID.String(),
			Position:      leg.Position,
			EventName:     leg.EventName,
			MarketType:    leg.MarketType,
			Selection:     leg.Selection,
			Odds:          leg.Odds,
			EventStartsAt: eventStartsAt,
			CreatedAt:     leg.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return response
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

func (s *Service) HandleTemboWebhook(ctx context.Context, envelope TemboWebhookEnvelope) error {
	if !validateTemboWebhookSignature(s.temboWebhookVerificationKey, envelope) {
		return ErrInvalidWebhookSignature
	}

	var payload TemboWebhookPayload
	if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
		return ErrInvalidWebhookPayload
	}

	providerReference := providerReferenceFromTemboPayload(payload)
	if providerReference == "" {
		return ErrInvalidWebhookPayload
	}

	request, err := s.store.GetPurchaseRequestByProviderReference(ctx, providerReference)
	if err != nil {
		return err
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	eventID, err := s.newUUID()
	if err != nil {
		return err
	}

	var signature *string
	if strings.TrimSpace(envelope.Signature) != "" {
		value := strings.TrimSpace(envelope.Signature)
		signature = &value
	}
	var providerEventID *string
	if strings.TrimSpace(payload.Event) != "" {
		value := strings.TrimSpace(payload.Event)
		providerEventID = &value
	}
	now := s.now().UTC()
	event := PaymentWebhookEvent{
		ID:                eventID,
		Provider:          s.providerID,
		ProviderEventID:   providerEventID,
		ProviderReference: &providerReference,
		PurchaseRequestID: &request.ID,
		Signature:         signature,
		Payload:           string(payloadBytes),
		ReceivedAt:        now,
		CreatedAt:         now,
	}
	if err := s.store.InsertWebhookEvent(ctx, event); err != nil {
		return err
	}

	providerTransactionID := providerTransactionIDFromTemboPayload(payload)
	status := strings.ToLower(strings.TrimSpace(payload.Transaction.Status))
	if status == "" {
		status = strings.ToLower(strings.TrimSpace(payload.Status))
	}

	var processingError *string
	switch status {
	case "", "success", "successful", "completed", "paid":
		if err := s.store.ConfirmPurchaseRequest(ctx, request.ID, providerTransactionID, now, s.platformCommissionBPS); err != nil {
			value := err.Error()
			processingError = &value
			_ = s.store.MarkWebhookEventProcessed(ctx, event.ID, now, processingError)
			return err
		}
	case "failed", "rejected", "cancelled", "expired":
		reason := strings.TrimSpace(payload.Message)
		if reason == "" {
			reason = status
		}
		finalStatus := finalFailureStatus(status)
		if err := s.store.MarkPurchaseRequestFailed(ctx, request.ID, finalStatus, reason, now); err != nil {
			value := err.Error()
			processingError = &value
			_ = s.store.MarkWebhookEventProcessed(ctx, event.ID, now, processingError)
			return err
		}
	default:
		// Unknown statuses are recorded but not finalized yet.
	}

	return s.store.MarkWebhookEventProcessed(ctx, event.ID, now, processingError)
}

func finalFailureStatus(status string) Status {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case string(StatusExpired):
		return StatusExpired
	case string(StatusCancelled), "canceled":
		return StatusCancelled
	default:
		return StatusFailed
	}
}

func (s *Service) ReconcilePending(ctx context.Context, limit int) (ReconciliationRunResult, error) {
	if limit <= 0 {
		limit = defaultReconciliationLimit
	}

	now := s.now().UTC()
	candidates, err := s.store.ListReconciliationCandidates(ctx, s.reconciliationCutoff(now), limit)
	if err != nil {
		return ReconciliationRunResult{}, err
	}

	result := ReconciliationRunResult{Checked: len(candidates)}
	for _, candidate := range candidates {
		status, err := s.reconcileOne(ctx, candidate, now)
		if err != nil {
			result.Errored++
			continue
		}
		switch status {
		case StatusConfirmed:
			result.Confirmed++
		case StatusFailed, StatusExpired, StatusCancelled:
			result.Failed++
		default:
			result.Pending++
		}
	}

	return result, nil
}

func (s *Service) ReconcileByID(ctx context.Context, purchaseRequestID uuid.UUID) (ReconciliationRunResult, error) {
	request, err := s.store.GetPurchaseRequestByID(ctx, purchaseRequestID)
	if err != nil {
		return ReconciliationRunResult{}, err
	}
	switch request.Status {
	case StatusConfirmed:
		return ReconciliationRunResult{Checked: 1, Confirmed: 1}, nil
	case StatusFailed, StatusExpired, StatusCancelled:
		return ReconciliationRunResult{Checked: 1, Failed: 1}, nil
	}

	status, err := s.reconcileOne(ctx, *request, s.now().UTC())
	result := ReconciliationRunResult{Checked: 1}
	if err != nil {
		result.Errored = 1
		return result, err
	}
	switch status {
	case StatusConfirmed:
		result.Confirmed = 1
	case StatusFailed, StatusExpired, StatusCancelled:
		result.Failed = 1
	default:
		result.Pending = 1
	}
	return result, nil
}

func (s *Service) reconciliationCutoff(now time.Time) time.Time {
	staleAfter := defaultReconciliationStaleAfter
	if s.requestTTL > 0 && s.requestTTL/2 < staleAfter {
		staleAfter = s.requestTTL / 2
	}
	return now.Add(-staleAfter)
}

func (s *Service) reconcileOne(ctx context.Context, request PurchaseRequest, now time.Time) (Status, error) {
	if stringValue(request.ProviderTransactionID) == "" && !request.ExpiresAt.After(now) {
		if err := s.store.RecordReconciliationAttempt(ctx, request.ID, now, nil); err != nil {
			return request.Status, err
		}
		if err := s.store.MarkPurchaseRequestFailed(ctx, request.ID, StatusExpired, "payment request expired before confirmation", now); err != nil {
			return request.Status, err
		}
		return StatusExpired, nil
	}

	statusResult, err := s.provider.GetCollectionStatus(ctx, CollectionStatusRequest{
		PurchaseRequestID:     request.ID,
		ProviderReference:     request.ProviderReference,
		ProviderTransactionID: request.ProviderTransactionID,
	})
	if err != nil {
		value := err.Error()
		_ = s.store.RecordReconciliationAttempt(ctx, request.ID, now, &value)
		return request.Status, err
	}

	if err := s.store.RecordReconciliationAttempt(ctx, request.ID, now, nil); err != nil {
		return request.Status, err
	}

	switch statusResult.Status {
	case StatusConfirmed:
		if err := s.store.ConfirmPurchaseRequest(ctx, request.ID, statusResult.ProviderTransactionID, now, s.platformCommissionBPS); err != nil {
			return request.Status, err
		}
		return StatusConfirmed, nil
	case StatusFailed, StatusExpired, StatusCancelled:
		reason := strings.TrimSpace(statusResult.FailureReason)
		if reason == "" {
			reason = string(statusResult.Status)
		}
		if err := s.store.MarkPurchaseRequestFailed(ctx, request.ID, statusResult.Status, reason, now); err != nil {
			return request.Status, err
		}
		return statusResult.Status, nil
	default:
		if !request.ExpiresAt.After(now) {
			if err := s.store.MarkPurchaseRequestFailed(ctx, request.ID, StatusExpired, "payment request expired before confirmation", now); err != nil {
				return request.Status, err
			}
			return StatusExpired, nil
		}
		return statusResult.Status, nil
	}
}
