package purchases

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Store interface {
	GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error)
	GetPurchasableBetslipByID(ctx context.Context, betslipID uuid.UUID, now time.Time) (*Betslip, error)
	HasSuccessfulPurchase(ctx context.Context, userID, betslipID uuid.UUID) (bool, error)
	InsertPurchaseRequest(ctx context.Context, request CreatePurchaseRequest) error
	GetPurchaseRequestByIDForUser(ctx context.Context, purchaseRequestID, userID uuid.UUID) (*PurchaseRequest, error)
	GetPurchaseRequestByID(ctx context.Context, purchaseRequestID uuid.UUID) (*PurchaseRequest, error)
	GetPurchaseRequestByProviderReference(ctx context.Context, providerReference string) (*PurchaseRequest, error)
	ListPurchaseRequestsByUserID(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]PurchaseRequest, int, error)
	ListReconciliationCandidates(ctx context.Context, staleBefore time.Time, limit int) ([]PurchaseRequest, error)
	GetPurchaseByIDForUser(ctx context.Context, purchaseID, userID uuid.UUID) (*Purchase, error)
	ListPurchasesByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Purchase, int, error)
	GetPurchasedBetslipByIDForUser(ctx context.Context, betslipID, userID uuid.UUID) (*PurchasedBetslip, error)
	ListPurchasedBetslipsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]PurchasedBetslip, int, error)
	MarkPurchaseRequestInitiated(ctx context.Context, purchaseRequestID uuid.UUID, providerTransactionID string, status Status, updatedAt time.Time) error
	MarkPurchaseRequestFailed(ctx context.Context, purchaseRequestID uuid.UUID, status Status, reason string, failedAt time.Time) error
	ConfirmPurchaseRequest(ctx context.Context, purchaseRequestID uuid.UUID, providerTransactionID string, confirmedAt time.Time, platformCommissionBPS int) error
	RecordReconciliationAttempt(ctx context.Context, purchaseRequestID uuid.UUID, reconciledAt time.Time, reconciliationError *string) error
	InsertWebhookEvent(ctx context.Context, event PaymentWebhookEvent) error
	MarkWebhookEventProcessed(ctx context.Context, eventID uuid.UUID, processedAt time.Time, processingError *string) error
}
