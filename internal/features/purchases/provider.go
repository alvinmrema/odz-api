package purchases

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type CollectionInitiation struct {
	PurchaseRequestID uuid.UUID
	ProviderReference string
	PhoneNumber       string
	MNO               MNO
	Amount            float64
	Currency          string
	RequestedAt       time.Time
	CallbackURL       string
}

type CollectionInitiationResult struct {
	ProviderTransactionID string
	Status                Status
}

type CollectionStatusRequest struct {
	PurchaseRequestID     uuid.UUID
	ProviderReference     string
	ProviderTransactionID *string
}

type CollectionStatusResult struct {
	ProviderTransactionID string
	Status                Status
	FailureReason         string
}

type Provider interface {
	InitiateCollection(ctx context.Context, request CollectionInitiation) (CollectionInitiationResult, error)
	GetCollectionStatus(ctx context.Context, request CollectionStatusRequest) (CollectionStatusResult, error)
}
