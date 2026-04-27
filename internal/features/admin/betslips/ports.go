package adminbetslips

import (
	"context"

	"github.com/google/uuid"
)

type Store interface {
	List(ctx context.Context, filter ListFilter) ([]BetslipRecord, int, error)
	GetByID(ctx context.Context, betslipID uuid.UUID) (*BetslipRecord, error)
	ApplyLegSettlement(ctx context.Context, update SettlementUpdate) (*BetslipRecord, error)
	InsertAuditLog(ctx context.Context, auditLog AuditLog) error
}
