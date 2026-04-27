package adminusers

import (
	"context"

	"github.com/google/uuid"
)

type Store interface {
	List(ctx context.Context, filter ListFilter) ([]User, int, error)
	GetByID(ctx context.Context, userID uuid.UUID) (*User, error)
	Insert(ctx context.Context, user CreateUser) error
	Update(ctx context.Context, update UserUpdate) error
	Delete(ctx context.Context, userID uuid.UUID) error
	InsertAuditLog(ctx context.Context, auditLog AuditLog) error
}
