package adminbookmakers

import (
	"context"

	"github.com/google/uuid"
)

type Store interface {
	List(ctx context.Context, filter ListFilter) ([]Bookmaker, int, error)
	GetByID(ctx context.Context, bookmakerID uuid.UUID) (*Bookmaker, error)
	Insert(ctx context.Context, bookmaker CreateBookmaker) error
	Update(ctx context.Context, update BookmakerUpdate) error
	Delete(ctx context.Context, bookmakerID uuid.UUID) error
	InsertAuditLog(ctx context.Context, auditLog AuditLog) error
}
