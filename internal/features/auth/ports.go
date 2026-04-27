package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("auth resource not found")
var ErrInvalidOTP = errors.New("invalid OTP code")
var ErrExpiredOTP = errors.New("OTP code has expired")
var ErrConsumedOTP = errors.New("OTP code has already been used")
var ErrAttemptsExceeded = errors.New("OTP attempt limit exceeded")
var ErrSuspendedUser = errors.New("user account is suspended")
var ErrRegistrationRequired = errors.New("registration required for this phone number")
var ErrUserAlreadyExists = errors.New("user already exists for this phone number")
var ErrInvalidRefreshToken = errors.New("invalid refresh token")
var ErrExpiredSession = errors.New("session has expired")
var ErrInvalidAccessToken = errors.New("invalid access token")
var ErrEmailRequired = errors.New("email is required before it can be verified")
var ErrEmailAlreadyVerified = errors.New("email is already verified")
var ErrInvalidEmailVerificationCode = errors.New("invalid email verification code")
var ErrExpiredEmailVerificationCode = errors.New("email verification code has expired")
var ErrConsumedEmailVerificationCode = errors.New("email verification code has already been used")

type Store interface {
	Insert(ctx context.Context, challenge OTPChallenge) error
	GetByPhoneAndPurpose(ctx context.Context, phone string, purpose OTPPurpose) (*OTPChallenge, error)
	IncrementAttempts(ctx context.Context, challengeID uuid.UUID) error
	ConsumeChallenge(ctx context.Context, challengeID uuid.UUID, consumedAt time.Time) error
	GetUserByPhone(ctx context.Context, phone string) (*User, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error)
	GetTipsterProfileByUserID(ctx context.Context, userID uuid.UUID) (*TipsterProfile, error)
	InsertUser(ctx context.Context, user User) error
	MarkUserPhoneVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error
	InsertSession(ctx context.Context, session Session) error
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*Session, error)
	UpdateSession(ctx context.Context, sessionID uuid.UUID, tokenHash string, lastActiveAt, expiresAt time.Time) error
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error
	RevokeAllSessionsByUserID(ctx context.Context, userID uuid.UUID) error
	UpsertEmailVerification(ctx context.Context, verification EmailVerification) error
	GetEmailVerificationByUserID(ctx context.Context, userID uuid.UUID) (*EmailVerification, error)
	ConsumeEmailVerification(ctx context.Context, verificationID uuid.UUID, consumedAt time.Time) error
	MarkUserEmailVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error
}

type OTPDispatcher interface {
	DispatchOTP(ctx context.Context, payload OTPDispatchPayload) error
}

type OTPDispatchPayload struct {
	Phone     string
	Code      string
	Purpose   OTPPurpose
	ExpiresAt time.Time
}

type EmailVerificationSender interface {
	DispatchEmailVerification(ctx context.Context, payload EmailVerificationPayload) error
}

type EmailVerificationPayload struct {
	Email     string
	Code      string
	ExpiresAt time.Time
}
