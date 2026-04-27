package adminauth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type fakeStore struct {
	admin                   *Admin
	adminByID               *Admin
	challenge               *LoginChallenge
	session                 *Session
	upsertedChallenge       LoginChallenge
	insertedSession         Session
	insertedAuditLogs       []AuditLog
	consumedChallengeID     uuid.UUID
	consumedChallengeAt     time.Time
	updatedLastLoginID      uuid.UUID
	updatedLastLoginAt      time.Time
	recordFailedAdminID     uuid.UUID
	recordFailedMaxAttempts int
	recordFailedAt          time.Time
	recordFailedStatus      Status
	err                     error
}

type fakeDispatcher struct {
	payload LoginOTPDispatchPayload
	called  bool
	err     error
}

func newTestService(store *fakeStore, dispatcher *fakeDispatcher) *Service {
	return NewService(
		store,
		dispatcher,
		"test-admin-otp-secret",
		"test-admin-session-secret",
		"test-admin-access-secret",
		5*time.Minute,
		12*time.Hour,
		10*time.Minute,
		5,
	)
}

func TestServiceRequestLoginOTPSendsChallenge(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	challengeID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.April, 3, 15, 0, 0, 0, time.UTC)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("StrongPass123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate bcrypt hash: %v", err)
	}

	store := &fakeStore{
		admin: &Admin{
			ID:           adminID,
			Email:        "admin@example.com",
			PasswordHash: string(passwordHash),
			Status:       StatusActive,
		},
	}
	dispatcher := &fakeDispatcher{}
	service := newTestService(store, dispatcher)
	service.now = func() time.Time { return now }
	service.newUUID = func() (uuid.UUID, error) { return challengeID, nil }
	service.generateOTP = func() (string, error) { return "123456", nil }

	response, err := service.RequestLoginOTP(context.Background(), LoginRequest{
		Email:    "Admin@example.com",
		Password: "StrongPass123",
	}, "Mozilla/5.0", "127.0.0.1:12345")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.upsertedChallenge.ID != challengeID {
		t.Fatalf("expected challenge ID %s, got %s", challengeID, store.upsertedChallenge.ID)
	}
	if store.upsertedChallenge.CodeHash == "123456" {
		t.Fatal("expected stored admin code to be hashed")
	}
	if !dispatcher.called {
		t.Fatal("expected dispatcher to be called")
	}
	if dispatcher.payload.Email != "admin@example.com" {
		t.Fatalf("expected normalized email, got %q", dispatcher.payload.Email)
	}
	if response.Email != "admin@example.com" {
		t.Fatalf("expected response email admin@example.com, got %q", response.Email)
	}
	if len(store.insertedAuditLogs) == 0 {
		t.Fatal("expected audit log to be recorded")
	}
}

func TestServiceRequestLoginOTPInvalidPasswordRecordsFailure(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("StrongPass123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate bcrypt hash: %v", err)
	}

	store := &fakeStore{
		admin: &Admin{
			ID:           adminID,
			Email:        "admin@example.com",
			PasswordHash: string(passwordHash),
			Status:       StatusActive,
		},
		recordFailedStatus: StatusActive,
	}
	service := newTestService(store, &fakeDispatcher{})
	now := time.Date(2026, time.April, 3, 15, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }

	_, err = service.RequestLoginOTP(context.Background(), LoginRequest{
		Email:    "admin@example.com",
		Password: "wrong-password",
	}, "", "")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
	if store.recordFailedAdminID != adminID {
		t.Fatalf("expected failed password attempt for admin %s, got %s", adminID, store.recordFailedAdminID)
	}
}

func TestServiceVerifyLoginOTPIssuesSession(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	challengeID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d6")
	now := time.Date(2026, time.April, 3, 15, 30, 0, 0, time.UTC)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("StrongPass123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate bcrypt hash: %v", err)
	}

	store := &fakeStore{
		admin: &Admin{
			ID:           adminID,
			Email:        "admin@example.com",
			PasswordHash: string(passwordHash),
			Status:       StatusActive,
		},
		challenge: &LoginChallenge{
			ID:          challengeID,
			AdminID:     adminID,
			Email:       "admin@example.com",
			Purpose:     PurposeLogin,
			Attempts:    0,
			MaxAttempts: 5,
			ExpiresAt:   now.Add(10 * time.Minute),
			CreatedAt:   now,
		},
	}
	service := newTestService(store, &fakeDispatcher{})
	service.now = func() time.Time { return now }
	ids := []uuid.UUID{
		sessionID,
		uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d7"),
	}
	service.newUUID = func() (uuid.UUID, error) {
		id := ids[0]
		ids = ids[1:]
		return id, nil
	}
	service.hashLoginCode = func(code string, adminID uuid.UUID, email string, purpose ChallengePurpose) string {
		_ = adminID
		_ = email
		_ = purpose
		return "hash-" + code
	}
	service.hashSessionToken = func(token string) string { return "session-hash-" + token }
	service.generateRefreshToken = func() (string, error) { return "refresh-token", nil }
	service.generateAccessToken = func(adminID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		return "access-token", now.Add(5 * time.Minute), nil
	}
	store.challenge.CodeHash = "hash-123456"

	response, err := service.VerifyLoginOTP(context.Background(), VerifyLoginRequest{
		Email: "admin@example.com",
		Code:  "123456",
	}, "Mozilla/5.0", "127.0.0.1:12345")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.AccessToken != "access-token" {
		t.Fatalf("expected access token, got %q", response.AccessToken)
	}
	if response.RefreshToken != "refresh-token" {
		t.Fatalf("expected refresh token, got %q", response.RefreshToken)
	}
	if store.insertedSession.ID != sessionID {
		t.Fatalf("expected session ID %s, got %s", sessionID, store.insertedSession.ID)
	}
	if store.consumedChallengeID != challengeID {
		t.Fatalf("expected consumed challenge ID %s, got %s", challengeID, store.consumedChallengeID)
	}
	if store.updatedLastLoginID != adminID {
		t.Fatalf("expected last login update for admin %s, got %s", adminID, store.updatedLastLoginID)
	}
}

func (f *fakeStore) GetByEmail(ctx context.Context, email string) (*Admin, error) {
	_ = ctx
	_ = email
	if f.err != nil {
		return nil, f.err
	}
	if f.admin == nil {
		return nil, ErrNotFound
	}
	admin := *f.admin
	return &admin, nil
}

func (f *fakeStore) GetByID(ctx context.Context, adminID uuid.UUID) (*Admin, error) {
	_ = ctx
	_ = adminID
	if f.err != nil {
		return nil, f.err
	}
	if f.adminByID != nil {
		admin := *f.adminByID
		return &admin, nil
	}
	if f.admin == nil {
		return nil, ErrNotFound
	}
	admin := *f.admin
	return &admin, nil
}

func (f *fakeStore) UpsertLoginChallenge(ctx context.Context, challenge LoginChallenge) error {
	_ = ctx
	f.upsertedChallenge = challenge
	return f.err
}

func (f *fakeStore) GetLoginChallengeByAdminIDAndPurpose(ctx context.Context, adminID uuid.UUID, purpose ChallengePurpose) (*LoginChallenge, error) {
	_ = ctx
	_ = adminID
	_ = purpose
	if f.err != nil {
		return nil, f.err
	}
	if f.challenge == nil {
		return nil, ErrNotFound
	}
	challenge := *f.challenge
	return &challenge, nil
}

func (f *fakeStore) IncrementChallengeAttempts(ctx context.Context, challengeID uuid.UUID) error {
	_ = ctx
	_ = challengeID
	return f.err
}

func (f *fakeStore) ConsumeLoginChallenge(ctx context.Context, challengeID uuid.UUID, consumedAt time.Time) error {
	_ = ctx
	f.consumedChallengeID = challengeID
	f.consumedChallengeAt = consumedAt
	return f.err
}

func (f *fakeStore) RecordFailedPasswordAttempt(ctx context.Context, adminID uuid.UUID, maxAttempts int, lockedAt time.Time) (Status, error) {
	_ = ctx
	f.recordFailedAdminID = adminID
	f.recordFailedMaxAttempts = maxAttempts
	f.recordFailedAt = lockedAt
	if f.err != nil {
		return "", f.err
	}
	return f.recordFailedStatus, nil
}

func (f *fakeStore) UpdateLastLogin(ctx context.Context, adminID uuid.UUID, lastLoginAt time.Time) error {
	_ = ctx
	f.updatedLastLoginID = adminID
	f.updatedLastLoginAt = lastLoginAt
	return f.err
}

func (f *fakeStore) InsertSession(ctx context.Context, session Session) error {
	_ = ctx
	f.insertedSession = session
	return f.err
}

func (f *fakeStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*Session, error) {
	_ = ctx
	_ = tokenHash
	if f.err != nil {
		return nil, f.err
	}
	if f.session == nil {
		return nil, ErrNotFound
	}
	session := *f.session
	return &session, nil
}

func (f *fakeStore) UpdateSession(ctx context.Context, sessionID uuid.UUID, tokenHash string, lastActiveAt, expiresAt time.Time) error {
	_ = ctx
	_ = sessionID
	_ = tokenHash
	_ = lastActiveAt
	_ = expiresAt
	return f.err
}

func (f *fakeStore) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	_ = ctx
	_ = tokenHash
	return f.err
}

func (f *fakeStore) RevokeAllSessionsByAdminID(ctx context.Context, adminID uuid.UUID) error {
	_ = ctx
	_ = adminID
	return f.err
}

func (f *fakeStore) InsertAuditLog(ctx context.Context, auditLog AuditLog) error {
	_ = ctx
	f.insertedAuditLogs = append(f.insertedAuditLogs, auditLog)
	return f.err
}

func (f *fakeDispatcher) DispatchLoginOTP(ctx context.Context, payload LoginOTPDispatchPayload) error {
	_ = ctx
	f.called = true
	f.payload = payload
	return f.err
}
