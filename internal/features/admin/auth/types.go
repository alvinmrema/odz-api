package adminauth

import (
	"time"

	"github.com/google/uuid"
)

const otpDigits = 6

type ChallengePurpose string

const (
	PurposeLogin ChallengePurpose = "login"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
	StatusLocked    Status = "locked"
)

type Admin struct {
	ID                  uuid.UUID
	Email               string
	PasswordHash        string
	Status              Status
	FailedLoginAttempts int
	LockedAt            *time.Time
	LastLoginAt         *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type LoginChallenge struct {
	ID          uuid.UUID
	AdminID     uuid.UUID
	Email       string
	CodeHash    string
	Purpose     ChallengePurpose
	Attempts    int16
	MaxAttempts int16
	ExpiresAt   time.Time
	ConsumedAt  *time.Time
	CreatedAt   time.Time
}

type Session struct {
	ID           uuid.UUID
	AdminID      uuid.UUID
	TokenHash    string
	DeviceInfo   *string
	IPAddress    *string
	Revoked      bool
	LastActiveAt time.Time
	ExpiresAt    time.Time
	CreatedAt    time.Time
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
