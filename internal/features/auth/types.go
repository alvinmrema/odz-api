package auth

import (
	"time"

	"github.com/google/uuid"
)

const otpDigits = 6

type OTPPurpose string

const (
	PurposeLogin             OTPPurpose = "login"
	PurposeSignup            OTPPurpose = "signup"
	PurposePhoneVerification OTPPurpose = "phone_verification"
)

type OTPChallenge struct {
	ID          uuid.UUID
	Phone       string
	OTPHash     string
	Purpose     OTPPurpose
	Attempts    int16
	MaxAttempts int16
	ExpiresAt   time.Time
	ConsumedAt  *time.Time
	CreatedAt   time.Time
}

type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
)

type User struct {
	ID            uuid.UUID
	Username      string
	Phone         string
	PhoneVerified bool
	Email         *string
	EmailVerified bool
	Status        UserStatus
	AvatarURL     *string
	LastLoginAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Session struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	TokenHash    string
	DeviceInfo   *string
	IPAddress    *string
	Revoked      bool
	LastActiveAt time.Time
	ExpiresAt    time.Time
	CreatedAt    time.Time
}

type EmailVerification struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TokenHash  string
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

type TipsterStatus string

const (
	TipsterStatusIssued    TipsterStatus = "issued"
	TipsterStatusActive    TipsterStatus = "active"
	TipsterStatusSuspended TipsterStatus = "suspended"
	TipsterStatusRevoked   TipsterStatus = "revoked"
)

type TipsterProfile struct {
	UserID       uuid.UUID
	DisplayName  string
	Bio          *string
	CategorySlug *string
	Verified     bool
	Status       TipsterStatus
	IssuedAt     time.Time
	ActivatedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
