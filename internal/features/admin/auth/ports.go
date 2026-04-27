package adminauth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Store interface {
	GetByEmail(ctx context.Context, email string) (*Admin, error)
	GetByID(ctx context.Context, adminID uuid.UUID) (*Admin, error)
	UpsertLoginChallenge(ctx context.Context, challenge LoginChallenge) error
	GetLoginChallengeByAdminIDAndPurpose(ctx context.Context, adminID uuid.UUID, purpose ChallengePurpose) (*LoginChallenge, error)
	IncrementChallengeAttempts(ctx context.Context, challengeID uuid.UUID) error
	ConsumeLoginChallenge(ctx context.Context, challengeID uuid.UUID, consumedAt time.Time) error
	RecordFailedPasswordAttempt(ctx context.Context, adminID uuid.UUID, maxAttempts int, lockedAt time.Time) (Status, error)
	UpdateLastLogin(ctx context.Context, adminID uuid.UUID, lastLoginAt time.Time) error
	InsertSession(ctx context.Context, session Session) error
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*Session, error)
	UpdateSession(ctx context.Context, sessionID uuid.UUID, tokenHash string, lastActiveAt, expiresAt time.Time) error
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error
	RevokeAllSessionsByAdminID(ctx context.Context, adminID uuid.UUID) error
	InsertAuditLog(ctx context.Context, auditLog AuditLog) error
}

type LoginOTPDispatcher interface {
	DispatchLoginOTP(ctx context.Context, payload LoginOTPDispatchPayload) error
}

type LoginOTPDispatchPayload struct {
	Email     string
	Code      string
	ExpiresAt time.Time
}
