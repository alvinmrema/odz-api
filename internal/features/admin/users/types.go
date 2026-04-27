package adminusers

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
)

type User struct {
	ID            uuid.UUID
	Username      string
	Phone         string
	PhoneVerified bool
	Email         *string
	EmailVerified bool
	Status        Status
	AvatarURL     *string
	LastLoginAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CreateUser struct {
	ID            uuid.UUID
	Username      string
	Phone         string
	PhoneVerified bool
	Email         *string
	EmailVerified bool
	Status        Status
	AvatarURL     *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type UserUpdate struct {
	UserID       uuid.UUID
	Username     *string
	SetUsername  bool
	Phone        *string
	SetPhone     bool
	Email        *string
	SetEmail     bool
	AvatarURL    *string
	SetAvatarURL bool
	Status       *Status
	SetStatus    bool
	UpdatedAt    time.Time
}

type ListFilter struct {
	Query  *string
	Status *Status
	Limit  int
	Offset int
}

type AuditLog struct {
	ID           uuid.UUID
	AdminID      *uuid.UUID
	Action       string
	ResourceType string
	ResourceID   *uuid.UUID
	Details      *string
	IPAddress    *string
	UserAgent    *string
	CreatedAt    time.Time
}
