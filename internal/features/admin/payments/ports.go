package adminpayments

import (
	"context"

	"github.com/google/uuid"
)

type Store interface {
	ListPurchaseRequests(ctx context.Context, filter ListPurchaseRequestsFilter) ([]PurchaseRequest, int, error)
	GetPurchaseRequestByID(ctx context.Context, purchaseRequestID uuid.UUID) (*PurchaseRequest, error)
	ListPurchases(ctx context.Context, filter ListPurchasesFilter) ([]Purchase, int, error)
	GetPurchaseByID(ctx context.Context, purchaseID uuid.UUID) (*Purchase, error)
	InsertAuditLog(ctx context.Context, auditLog AuditLog) error
}
