package purchases

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	user                     *User
	betslip                  *Betslip
	purchased                bool
	record                   *PurchaseRequest
	records                  []PurchaseRequest
	reconciliationCandidates []PurchaseRequest
	purchase                 *Purchase
	purchases                []Purchase
	purchasedBetslip         *PurchasedBetslip
	purchasedBetslips        []PurchasedBetslip
	total                    int
	inserted                 CreatePurchaseRequest
	initiated                struct {
		id                    uuid.UUID
		providerTransactionID string
		status                Status
	}
	failed struct {
		id     uuid.UUID
		status Status
		reason string
	}
	confirmedID         uuid.UUID
	reconciledID        uuid.UUID
	reconciliationError *string
	webhookEvent        *PaymentWebhookEvent
	err                 error
	purchasedErr        error
}

type fakeProvider struct {
	result       CollectionInitiationResult
	statusResult CollectionStatusResult
	err          error
	statusErr    error
}

func (f *fakeProvider) InitiateCollection(ctx context.Context, request CollectionInitiation) (CollectionInitiationResult, error) {
	_ = ctx
	_ = request
	if f.err != nil {
		return CollectionInitiationResult{}, f.err
	}
	return f.result, nil
}

func (f *fakeProvider) GetCollectionStatus(ctx context.Context, request CollectionStatusRequest) (CollectionStatusResult, error) {
	_ = ctx
	_ = request
	if f.statusErr != nil {
		return CollectionStatusResult{}, f.statusErr
	}
	return f.statusResult, nil
}

func (f *fakeStore) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.user == nil {
		return nil, ErrNotFound
	}
	return f.user, nil
}

func (f *fakeStore) GetPurchasableBetslipByID(ctx context.Context, betslipID uuid.UUID, now time.Time) (*Betslip, error) {
	_ = ctx
	_ = betslipID
	_ = now
	if f.err != nil {
		return nil, f.err
	}
	if f.betslip == nil {
		return nil, ErrBetslipNotAvailable
	}
	return f.betslip, nil
}

func (f *fakeStore) HasSuccessfulPurchase(ctx context.Context, userID, betslipID uuid.UUID) (bool, error) {
	_ = ctx
	_ = userID
	_ = betslipID
	return f.purchased, f.purchasedErr
}

func (f *fakeStore) InsertPurchaseRequest(ctx context.Context, request CreatePurchaseRequest) error {
	_ = ctx
	f.inserted = request
	return f.err
}

func (f *fakeStore) GetPurchaseRequestByIDForUser(ctx context.Context, purchaseRequestID, userID uuid.UUID) (*PurchaseRequest, error) {
	_ = ctx
	_ = purchaseRequestID
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.record == nil {
		return nil, ErrNotFound
	}
	return f.record, nil
}

func (f *fakeStore) GetPurchaseRequestByID(ctx context.Context, purchaseRequestID uuid.UUID) (*PurchaseRequest, error) {
	_ = ctx
	_ = purchaseRequestID
	if f.err != nil {
		return nil, f.err
	}
	if f.record == nil {
		return nil, ErrNotFound
	}
	return f.record, nil
}

func (f *fakeStore) GetPurchaseByIDForUser(ctx context.Context, purchaseID, userID uuid.UUID) (*Purchase, error) {
	_ = ctx
	_ = purchaseID
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.purchase == nil {
		return nil, ErrNotFound
	}
	return f.purchase, nil
}

func (f *fakeStore) ListPurchaseRequestsByUserID(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]PurchaseRequest, int, error) {
	_ = ctx
	_ = userID
	_ = filter
	return f.records, f.total, f.err
}

func (f *fakeStore) ListReconciliationCandidates(ctx context.Context, staleBefore time.Time, limit int) ([]PurchaseRequest, error) {
	_ = ctx
	_ = staleBefore
	_ = limit
	return f.reconciliationCandidates, f.err
}

func (f *fakeStore) ListPurchasesByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Purchase, int, error) {
	_ = ctx
	_ = userID
	_ = limit
	_ = offset
	return f.purchases, f.total, f.err
}

func (f *fakeStore) GetPurchasedBetslipByIDForUser(ctx context.Context, betslipID, userID uuid.UUID) (*PurchasedBetslip, error) {
	_ = ctx
	_ = betslipID
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.purchasedBetslip == nil {
		return nil, ErrNotFound
	}
	return f.purchasedBetslip, nil
}

func (f *fakeStore) ListPurchasedBetslipsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]PurchasedBetslip, int, error) {
	_ = ctx
	_ = userID
	_ = limit
	_ = offset
	return f.purchasedBetslips, f.total, f.err
}

func (f *fakeStore) GetPurchaseRequestByProviderReference(ctx context.Context, providerReference string) (*PurchaseRequest, error) {
	_ = ctx
	_ = providerReference
	if f.err != nil {
		return nil, f.err
	}
	if f.record == nil {
		return nil, ErrNotFound
	}
	return f.record, nil
}

func (f *fakeStore) MarkPurchaseRequestInitiated(ctx context.Context, purchaseRequestID uuid.UUID, providerTransactionID string, status Status, updatedAt time.Time) error {
	_ = ctx
	_ = updatedAt
	f.initiated.id = purchaseRequestID
	f.initiated.providerTransactionID = providerTransactionID
	f.initiated.status = status
	return f.err
}

func (f *fakeStore) MarkPurchaseRequestFailed(ctx context.Context, purchaseRequestID uuid.UUID, status Status, reason string, failedAt time.Time) error {
	_ = ctx
	_ = failedAt
	f.failed.id = purchaseRequestID
	f.failed.status = status
	f.failed.reason = reason
	return f.err
}

func (f *fakeStore) ConfirmPurchaseRequest(ctx context.Context, purchaseRequestID uuid.UUID, providerTransactionID string, confirmedAt time.Time, platformCommissionBPS int) error {
	_ = ctx
	_ = providerTransactionID
	_ = confirmedAt
	_ = platformCommissionBPS
	f.confirmedID = purchaseRequestID
	return f.err
}

func (f *fakeStore) RecordReconciliationAttempt(ctx context.Context, purchaseRequestID uuid.UUID, reconciledAt time.Time, reconciliationError *string) error {
	_ = ctx
	_ = reconciledAt
	f.reconciledID = purchaseRequestID
	f.reconciliationError = reconciliationError
	return f.err
}

func (f *fakeStore) InsertWebhookEvent(ctx context.Context, event PaymentWebhookEvent) error {
	_ = ctx
	f.webhookEvent = &event
	return f.err
}

func (f *fakeStore) MarkWebhookEventProcessed(ctx context.Context, eventID uuid.UUID, processedAt time.Time, processingError *string) error {
	_ = ctx
	_ = eventID
	_ = processedAt
	_ = processingError
	return f.err
}

func TestServiceCreatePurchaseRequest(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	now := time.Date(2026, time.April, 11, 12, 0, 0, 0, time.UTC)
	store := &fakeStore{
		user:    &User{ID: userID, Status: UserStatusActive},
		betslip: &Betslip{ID: betslipID, StakePrice: 2500, ExpiresAt: now.Add(time.Hour)},
	}

	service := NewService(store, &fakeProvider{
		result: CollectionInitiationResult{
			ProviderTransactionID: "txn-123",
			Status:                StatusPendingCustomer,
		},
	}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)
	service.now = func() time.Time { return now }
	service.newUUID = func() (uuid.UUID, error) { return uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"), nil }

	response, err := service.Create(context.Background(), userID, betslipID, CreatePurchaseRequestRequest{
		PhoneNumber: "255712345678",
		MNO:         MNOVodacom,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.Amount != 2500 {
		t.Fatalf("expected amount 2500, got %v", response.Amount)
	}
	if store.inserted.Status != StatusCreated {
		t.Fatalf("expected status created, got %q", store.inserted.Status)
	}
	if store.initiated.status != StatusPendingCustomer {
		t.Fatalf("expected initiated status pending_customer, got %q", store.initiated.status)
	}
}

func TestServiceCreatePurchaseRequestRejectsExpiredBetslip(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	betslipID := uuid.New()
	now := time.Date(2026, time.April, 11, 12, 0, 0, 0, time.UTC)
	store := &fakeStore{
		user:    &User{ID: userID, Status: UserStatusActive},
		betslip: &Betslip{ID: betslipID, StakePrice: 2500, ExpiresAt: now.Add(-time.Minute)},
	}

	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)
	service.now = func() time.Time { return now }

	_, err := service.Create(context.Background(), userID, betslipID, CreatePurchaseRequestRequest{
		PhoneNumber: "255712345678",
		MNO:         MNOVodacom,
	})
	if err != ErrBetslipExpired {
		t.Fatalf("expected ErrBetslipExpired, got %v", err)
	}
}

func TestServiceHandleTemboWebhookConfirmsPurchase(t *testing.T) {
	t.Parallel()

	requestID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	store := &fakeStore{
		record: &PurchaseRequest{
			ID:                requestID,
			ProviderReference: "pr_123",
		},
	}

	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)

	err := service.HandleTemboWebhook(context.Background(), TemboWebhookEnvelope{
		Timestamp: "2026-04-11T10:00:00Z",
		Signature: "",
		Payload:   []byte(`{"event":"transaction.created","transaction":{"id":"tembo-1","reference":"pr_123","status":"success"}}`),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.confirmedID != requestID {
		t.Fatalf("expected confirmed request %s, got %s", requestID, store.confirmedID)
	}
	if store.webhookEvent == nil {
		t.Fatalf("expected webhook event to be recorded")
	}
}

func TestServiceHandleTemboWebhookMarksExpiredPurchaseRequest(t *testing.T) {
	t.Parallel()

	requestID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	store := &fakeStore{
		record: &PurchaseRequest{
			ID:                requestID,
			ProviderReference: "pr_456",
		},
	}

	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)

	err := service.HandleTemboWebhook(context.Background(), TemboWebhookEnvelope{
		Timestamp: "2026-04-11T10:00:00Z",
		Signature: "",
		Payload:   []byte(`{"event":"transaction.updated","transaction":{"id":"tembo-2","reference":"pr_456","status":"expired"},"message":"request expired"}`),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.failed.id != requestID {
		t.Fatalf("expected failed request %s, got %s", requestID, store.failed.id)
	}
	if store.failed.status != StatusExpired {
		t.Fatalf("expected expired status, got %q", store.failed.status)
	}
	if store.failed.reason != "request expired" {
		t.Fatalf("expected failure reason to be recorded, got %q", store.failed.reason)
	}
}

func TestServiceReconcilePendingConfirmsPurchaseRequest(t *testing.T) {
	t.Parallel()

	requestID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	transactionID := "tembo-3"
	now := time.Date(2026, time.April, 11, 12, 0, 0, 0, time.UTC)
	store := &fakeStore{
		reconciliationCandidates: []PurchaseRequest{
			{
				ID:                    requestID,
				Status:                StatusPendingCustomer,
				ProviderReference:     "pr_789",
				ProviderTransactionID: &transactionID,
				ExpiresAt:             now.Add(time.Minute),
			},
		},
	}

	service := NewService(store, &fakeProvider{
		statusResult: CollectionStatusResult{
			ProviderTransactionID: transactionID,
			Status:                StatusConfirmed,
		},
	}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)
	service.now = func() time.Time { return now }

	result, err := service.ReconcilePending(context.Background(), 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Confirmed != 1 {
		t.Fatalf("expected 1 confirmed request, got %d", result.Confirmed)
	}
	if store.reconciledID != requestID {
		t.Fatalf("expected reconciled request %s, got %s", requestID, store.reconciledID)
	}
	if store.confirmedID != requestID {
		t.Fatalf("expected confirmed request %s, got %s", requestID, store.confirmedID)
	}
}

func TestServiceReconcilePendingExpiresStaleRequest(t *testing.T) {
	t.Parallel()

	requestID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d6")
	now := time.Date(2026, time.April, 11, 12, 0, 0, 0, time.UTC)
	store := &fakeStore{
		reconciliationCandidates: []PurchaseRequest{
			{
				ID:                requestID,
				Status:            StatusPendingCustomer,
				ProviderReference: "pr_790",
				ExpiresAt:         now.Add(-time.Minute),
			},
		},
	}

	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)
	service.now = func() time.Time { return now }

	result, err := service.ReconcilePending(context.Background(), 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Failed != 1 {
		t.Fatalf("expected 1 failed request, got %d", result.Failed)
	}
	if store.failed.status != StatusExpired {
		t.Fatalf("expected expired status, got %q", store.failed.status)
	}
}

func TestServiceListPurchases(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7901")
	purchaseID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7902")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7903")
	requestID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7904")
	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7905")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7906")
	now := time.Date(2026, time.April, 11, 15, 0, 0, 0, time.UTC)
	store := &fakeStore{
		purchases: []Purchase{
			{
				ID:                purchaseID,
				UserID:            userID,
				BetslipID:         betslipID,
				PurchaseRequestID: &requestID,
				Amount:            2500,
				PurchasedAt:       now.Add(-time.Hour),
				CreatedAt:         now.Add(-time.Hour),
				Betslip: PurchasedBetslip{
					ID:                 betslipID,
					Title:              "Weekend Acca",
					Sport:              "football",
					ExpiresAt:          now.Add(time.Hour),
					TipsterUserID:      tipsterID,
					TipsterDisplayName: "Tipster Prime",
					BookmakerID:        bookmakerID,
					BookmakerName:      "Betway",
					BookmakerCode:      "betway",
				},
			},
		},
		total: 1,
	}

	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:3000", "", 2000)
	service.now = func() time.Time { return now }

	response, err := service.ListPurchases(context.Background(), userID, 20, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(response.Purchases) != 1 {
		t.Fatalf("expected 1 purchase, got %d", len(response.Purchases))
	}
	if response.Purchases[0].Betslip.Title != "Weekend Acca" {
		t.Fatalf("expected betslip title Weekend Acca, got %q", response.Purchases[0].Betslip.Title)
	}
	if response.Purchases[0].Betslip.IsExpired {
		t.Fatalf("expected non-expired betslip")
	}
}

func TestServiceGetPurchasedBetslipByID(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7921")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7922")
	now := time.Date(2026, time.April, 11, 15, 0, 0, 0, time.UTC)
	description := "Unlocked betslip"
	store := &fakeStore{
		purchasedBetslip: &PurchasedBetslip{
			ID:                 betslipID,
			Title:              "Weekend Acca",
			Description:        &description,
			TotalOdds:          4.35,
			StakePrice:         2500,
			RiskLevel:          "medium",
			Sport:              "football",
			ExpiresAt:          now.Add(time.Hour),
			TipsterUserID:      uuid.New(),
			TipsterDisplayName: "Tipster Prime",
			BookmakerID:        uuid.New(),
			BookmakerName:      "Betway",
			BookmakerCode:      "betway",
			Legs: []PurchasedLeg{
				{ID: uuid.New(), BetslipID: betslipID, Position: 1, EventName: "A vs B", MarketType: "match_winner", Selection: "A", Odds: 1.85, CreatedAt: now},
			},
		},
	}

	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:3000", "", 2000)
	service.now = func() time.Time { return now }

	response, err := service.GetPurchasedBetslipByID(context.Background(), userID, betslipID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.Title != "Weekend Acca" {
		t.Fatalf("expected title Weekend Acca, got %q", response.Title)
	}
	if len(response.Legs) != 1 {
		t.Fatalf("expected 1 leg, got %d", len(response.Legs))
	}
}
