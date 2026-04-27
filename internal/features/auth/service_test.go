package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeOTPStore struct {
	inserted                    OTPChallenge
	called                      bool
	err                         error
	getChallenge                *OTPChallenge
	getEmailVerification        *EmailVerification
	getUser                     *User
	getUserByID                 *User
	getTipsterProfile           *TipsterProfile
	getSession                  *Session
	incrementedID               uuid.UUID
	consumedID                  uuid.UUID
	consumedAt                  time.Time
	upsertedEmailVerification   EmailVerification
	consumedEmailVerificationID uuid.UUID
	consumedEmailVerificationAt time.Time
	insertedUser                User
	insertedSession             Session
	markPhoneVerifiedID         uuid.UUID
	markPhoneVerifiedAt         time.Time
	markEmailVerifiedID         uuid.UUID
	markEmailVerifiedAt         time.Time
	updatedSessionID            uuid.UUID
	updatedSessionTokenHash     string
	updatedSessionLastActive    time.Time
	updatedSessionExpiresAt     time.Time
	revokedTokenHash            string
	revokedAllSessionsUserID    uuid.UUID
}

type fakeOTPDispatcher struct {
	payload OTPDispatchPayload
	called  bool
	err     error
}

func TestServiceRequestEmailVerification(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	verificationID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	email := "alvin@example.com"
	now := time.Date(2026, time.March, 31, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getUserByID: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Email:         &email,
			EmailVerified: false,
			Status:        UserStatusActive,
		},
	}
	emailSender := &fakeEmailVerificationSender{}
	service := newTestService(store, &fakeOTPDispatcher{}, emailSender)
	service.now = func() time.Time { return now }
	service.newUUID = func() (uuid.UUID, error) { return verificationID, nil }
	service.generateOTP = func() (string, error) { return "123456", nil }

	response, err := service.RequestEmailVerification(context.Background(), userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if store.upsertedEmailVerification.ID != verificationID {
		t.Fatalf("expected verification ID %s, got %s", verificationID, store.upsertedEmailVerification.ID)
	}
	if store.upsertedEmailVerification.TokenHash == "123456" {
		t.Fatal("expected stored email verification token to be hashed")
	}
	if !emailSender.called {
		t.Fatal("expected email sender to be called")
	}
	if emailSender.payload.Email != email {
		t.Fatalf("expected email %q, got %q", email, emailSender.payload.Email)
	}
	if emailSender.payload.Code != "123456" {
		t.Fatalf("expected code 123456, got %q", emailSender.payload.Code)
	}
	if response.Email != email {
		t.Fatalf("expected email %q in response, got %q", email, response.Email)
	}
}

func TestServiceVerifyEmailMarksUserAsVerified(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	verificationID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	email := "alvin@example.com"
	now := time.Date(2026, time.March, 31, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getUserByID: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Email:         &email,
			EmailVerified: false,
			Status:        UserStatusActive,
		},
		getEmailVerification: &EmailVerification{
			ID:        verificationID,
			UserID:    userID,
			TokenHash: "",
			ExpiresAt: now.Add(10 * time.Minute),
			CreatedAt: now,
		},
	}

	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	store.getEmailVerification.TokenHash = service.hashEmailVerificationCode("123456", userID, email)

	response, err := service.VerifyEmail(context.Background(), userID, VerifyEmailRequest{Code: "123456"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if store.markEmailVerifiedID != userID {
		t.Fatalf("expected email verified for user %s, got %s", userID, store.markEmailVerifiedID)
	}
	if store.consumedEmailVerificationID != verificationID {
		t.Fatalf("expected consumed verification ID %s, got %s", verificationID, store.consumedEmailVerificationID)
	}
	if !response.EmailVerified {
		t.Fatal("expected email_verified to be true in response")
	}
}

type fakeEmailVerificationSender struct {
	payload EmailVerificationPayload
	called  bool
	err     error
}

func newTestService(store *fakeOTPStore, dispatcher *fakeOTPDispatcher, emailSender *fakeEmailVerificationSender) *Service {
	return NewService(
		store,
		dispatcher,
		emailSender,
		"test-otp-secret",
		"test-session-secret",
		"test-access-secret",
		10*time.Minute,
		24*time.Hour,
	)
}

func (f *fakeOTPStore) Insert(ctx context.Context, challenge OTPChallenge) error {
	_ = ctx
	f.called = true
	f.inserted = challenge

	return f.err
}

func (f *fakeOTPStore) GetByPhoneAndPurpose(ctx context.Context, phone string, purpose OTPPurpose) (*OTPChallenge, error) {
	_ = ctx
	_ = phone
	_ = purpose

	if f.getChallenge == nil {
		return nil, ErrNotFound
	}
	return f.getChallenge, nil
}

func (f *fakeOTPStore) IncrementAttempts(ctx context.Context, challengeID uuid.UUID) error {
	_ = ctx
	f.incrementedID = challengeID
	return f.err
}

func (f *fakeOTPStore) ConsumeChallenge(ctx context.Context, challengeID uuid.UUID, consumedAt time.Time) error {
	_ = ctx
	f.consumedID = challengeID
	f.consumedAt = consumedAt
	return f.err
}

func (f *fakeOTPStore) GetUserByPhone(ctx context.Context, phone string) (*User, error) {
	_ = ctx
	_ = phone

	if f.getUser == nil {
		return nil, ErrNotFound
	}
	return f.getUser, nil
}

func (f *fakeOTPStore) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	_ = ctx
	_ = userID

	if f.getUserByID == nil {
		return nil, ErrNotFound
	}
	return f.getUserByID, nil
}

func (f *fakeOTPStore) GetTipsterProfileByUserID(ctx context.Context, userID uuid.UUID) (*TipsterProfile, error) {
	_ = ctx
	_ = userID

	if f.getTipsterProfile == nil {
		return nil, ErrNotFound
	}
	return f.getTipsterProfile, nil
}

func (f *fakeOTPStore) UpsertEmailVerification(ctx context.Context, verification EmailVerification) error {
	_ = ctx
	f.upsertedEmailVerification = verification
	return f.err
}

func (f *fakeOTPStore) GetEmailVerificationByUserID(ctx context.Context, userID uuid.UUID) (*EmailVerification, error) {
	_ = ctx
	_ = userID

	if f.getEmailVerification == nil {
		return nil, ErrNotFound
	}
	return f.getEmailVerification, nil
}

func (f *fakeOTPStore) ConsumeEmailVerification(ctx context.Context, verificationID uuid.UUID, consumedAt time.Time) error {
	_ = ctx
	f.consumedEmailVerificationID = verificationID
	f.consumedEmailVerificationAt = consumedAt
	return f.err
}

func (f *fakeOTPStore) InsertUser(ctx context.Context, user User) error {
	_ = ctx
	f.insertedUser = user
	return f.err
}

func (f *fakeOTPStore) MarkUserPhoneVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error {
	_ = ctx
	f.markPhoneVerifiedID = userID
	f.markPhoneVerifiedAt = verifiedAt
	return f.err
}

func (f *fakeOTPStore) MarkUserEmailVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error {
	_ = ctx
	f.markEmailVerifiedID = userID
	f.markEmailVerifiedAt = verifiedAt
	return f.err
}

func (f *fakeOTPStore) InsertSession(ctx context.Context, session Session) error {
	_ = ctx
	f.insertedSession = session
	return f.err
}

func (f *fakeOTPStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*Session, error) {
	_ = ctx
	_ = tokenHash

	if f.getSession == nil {
		return nil, ErrNotFound
	}
	return f.getSession, nil
}

func (f *fakeOTPStore) UpdateSession(ctx context.Context, sessionID uuid.UUID, tokenHash string, lastActiveAt, expiresAt time.Time) error {
	_ = ctx
	f.updatedSessionID = sessionID
	f.updatedSessionTokenHash = tokenHash
	f.updatedSessionLastActive = lastActiveAt
	f.updatedSessionExpiresAt = expiresAt
	return f.err
}

func (f *fakeOTPStore) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	_ = ctx
	f.revokedTokenHash = tokenHash
	return f.err
}

func (f *fakeOTPStore) RevokeAllSessionsByUserID(ctx context.Context, userID uuid.UUID) error {
	_ = ctx
	f.revokedAllSessionsUserID = userID
	return f.err
}

func (f *fakeOTPDispatcher) DispatchOTP(ctx context.Context, payload OTPDispatchPayload) error {
	_ = ctx
	f.called = true
	f.payload = payload

	return f.err
}

func (f *fakeEmailVerificationSender) DispatchEmailVerification(ctx context.Context, payload EmailVerificationPayload) error {
	_ = ctx
	f.called = true
	f.payload = payload
	return f.err
}

func TestServiceRequestOTP(t *testing.T) {
	t.Parallel()

	store := &fakeOTPStore{}
	dispatcher := &fakeOTPDispatcher{}
	expectedID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	expectedNow := time.Date(2026, time.March, 26, 10, 30, 0, 0, time.UTC)

	service := newTestService(store, dispatcher, &fakeEmailVerificationSender{})
	service.newUUID = func() (uuid.UUID, error) { return expectedID, nil }
	service.now = func() time.Time { return expectedNow }
	service.generateOTP = func() (string, error) { return "123456", nil }

	response, err := service.RequestOTP(context.Background(), RequestOTPRequest{
		PhoneNumber: "+255712345678",
		Purpose:     PurposeLogin,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !store.called {
		t.Fatal("expected OTP store Insert to be called")
	}
	if store.inserted.OTPHash == "123456" {
		t.Fatal("expected OTP hash in storage to differ from the raw OTP")
	}
	if store.inserted.Attempts != 0 {
		t.Fatalf("expected attempts to start at 0, got %d", store.inserted.Attempts)
	}
	if store.inserted.Purpose != PurposeLogin {
		t.Fatalf("expected purpose %q, got %q", PurposeLogin, store.inserted.Purpose)
	}
	if store.inserted.MaxAttempts != 5 {
		t.Fatalf("expected max attempts 5, got %d", store.inserted.MaxAttempts)
	}
	if !dispatcher.called {
		t.Fatal("expected dispatcher to be called")
	}
	if dispatcher.payload.Code != "123456" {
		t.Fatalf("expected raw OTP to be sent to dispatcher, got %q", dispatcher.payload.Code)
	}
	if dispatcher.payload.Phone != "+255712345678" {
		t.Fatalf("expected dispatcher phone to match request, got %q", dispatcher.payload.Phone)
	}
	if response.PhoneNumber != "+255712345678" {
		t.Fatalf("expected phone number to round-trip, got %q", response.PhoneNumber)
	}
	if response.Message != "OTP sent successfully" {
		t.Fatalf("expected success message, got %q", response.Message)
	}
	if response.ExpiresAt.Sub(expectedNow) != 5*time.Minute {
		t.Fatalf("expected expiry to be 5 minutes after creation, got %s", response.ExpiresAt.Sub(expectedNow))
	}
}

func TestServiceVerifyOTPAuthenticatesExistingUser(t *testing.T) {
	t.Parallel()

	challengeID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getChallenge: &OTPChallenge{
			ID:          challengeID,
			Phone:       "+255712345678",
			OTPHash:     "",
			Purpose:     PurposeLogin,
			Attempts:    0,
			MaxAttempts: 5,
			ExpiresAt:   now.Add(5 * time.Minute),
			CreatedAt:   now,
		},
		getUser: &User{
			ID:            userID,
			Username:      "existing_user",
			Phone:         "+255712345678",
			PhoneVerified: false,
			Status:        UserStatusActive,
			CreatedAt:     now.Add(-time.Hour),
			UpdatedAt:     now.Add(-time.Hour),
		},
	}
	dispatcher := &fakeOTPDispatcher{}
	service := newTestService(store, dispatcher, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	ids := []uuid.UUID{sessionID}
	service.newUUID = func() (uuid.UUID, error) {
		id := ids[0]
		ids = ids[1:]
		return id, nil
	}
	service.hashOTP = func(code, phone string, purpose OTPPurpose) string {
		_ = phone
		_ = purpose
		return "hashed-" + code
	}
	service.hashSessionToken = func(token string) string { return "session-hash-" + token }
	service.generateRefreshToken = func() (string, error) { return "raw-refresh-token", nil }
	service.generateAccessToken = func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		_ = userID
		_ = sessionID
		return "access-jwt", now.Add(10 * time.Minute), nil
	}
	store.getChallenge.OTPHash = "hashed-123456"

	response, err := service.VerifyOTP(context.Background(), VerifyOTPRequest{
		PhoneNumber: "+255712345678",
		Code:        "123456",
	}, "Go-http-client/1.1", "127.0.0.1:12345")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if store.insertedUser.ID != uuid.Nil {
		t.Fatalf("expected no new user to be inserted, got %s", store.insertedUser.ID)
	}
	if store.insertedSession.ID != sessionID {
		t.Fatalf("expected session ID %s, got %s", sessionID, store.insertedSession.ID)
	}
	if store.insertedSession.TokenHash != "session-hash-raw-refresh-token" {
		t.Fatalf("expected hashed refresh token, got %q", store.insertedSession.TokenHash)
	}
	if store.consumedID != challengeID {
		t.Fatalf("expected consumed challenge ID %s, got %s", challengeID, store.consumedID)
	}
	if response.AccessToken != "access-jwt" {
		t.Fatalf("expected access token in response, got %q", response.AccessToken)
	}
	if response.RefreshToken != "raw-refresh-token" {
		t.Fatalf("expected refresh token in response, got %q", response.RefreshToken)
	}
	if response.User.Phone != "+255712345678" {
		t.Fatalf("expected phone in response, got %q", response.User.Phone)
	}
	if !response.User.PhoneVerified {
		t.Fatal("expected phone to be verified in response")
	}
	if store.markPhoneVerifiedID != userID {
		t.Fatalf("expected phone verified for user %s, got %s", userID, store.markPhoneVerifiedID)
	}
}

func TestServiceVerifyOTPIncrementsAttemptsOnInvalidCode(t *testing.T) {
	t.Parallel()

	challengeID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)
	store := &fakeOTPStore{
		getChallenge: &OTPChallenge{
			ID:          challengeID,
			Phone:       "+255712345678",
			OTPHash:     "expected-hash",
			Purpose:     PurposeLogin,
			Attempts:    0,
			MaxAttempts: 5,
			ExpiresAt:   now.Add(5 * time.Minute),
			CreatedAt:   now,
		},
	}
	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	service.hashOTP = func(code, phone string, purpose OTPPurpose) string {
		_ = phone
		_ = purpose
		return "wrong-" + code
	}

	_, err := service.VerifyOTP(context.Background(), VerifyOTPRequest{
		PhoneNumber: "+255712345678",
		Code:        "123456",
	}, "", "")
	if !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("expected ErrInvalidOTP, got %v", err)
	}
	if store.incrementedID != challengeID {
		t.Fatalf("expected incremented challenge ID %s, got %s", challengeID, store.incrementedID)
	}
}

func TestServiceVerifyOTPRequiresRegistrationForUnknownUser(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)
	store := &fakeOTPStore{
		getChallenge: &OTPChallenge{
			ID:          uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"),
			Phone:       "+255712345678",
			OTPHash:     "hashed-123456",
			Purpose:     PurposeLogin,
			Attempts:    0,
			MaxAttempts: 5,
			ExpiresAt:   now.Add(5 * time.Minute),
			CreatedAt:   now,
		},
	}
	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	service.hashOTP = func(code, phone string, purpose OTPPurpose) string {
		_ = phone
		_ = purpose
		return "hashed-" + code
	}

	_, err := service.VerifyOTP(context.Background(), VerifyOTPRequest{
		PhoneNumber: "+255712345678",
		Code:        "123456",
	}, "", "")
	if !errors.Is(err, ErrRegistrationRequired) {
		t.Fatalf("expected ErrRegistrationRequired, got %v", err)
	}
}

func TestServiceGetAuthStateIncludesTipsterCapabilities(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.April, 3, 12, 0, 0, 0, time.UTC)
	email := "alvin@example.com"
	category := "football"

	store := &fakeOTPStore{
		getUserByID: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Email:         &email,
			EmailVerified: true,
			Status:        UserStatusActive,
		},
		getTipsterProfile: &TipsterProfile{
			UserID:       userID,
			DisplayName:  "Alvin Pro",
			CategorySlug: &category,
			Verified:     true,
			Status:       TipsterStatusActive,
			IssuedAt:     now.Add(-24 * time.Hour),
			CreatedAt:    now.Add(-24 * time.Hour),
			UpdatedAt:    now.Add(-time.Hour),
		},
	}

	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	response, err := service.GetAuthState(context.Background(), AccessTokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		IssuedAt:  now,
		ExpiresAt: now.Add(10 * time.Minute),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !response.IsTipster {
		t.Fatal("expected is_tipster to be true")
	}
	if !response.CanAccessTipsterFeatures {
		t.Fatal("expected can_access_tipster_features to be true")
	}
	if response.Tipster == nil {
		t.Fatal("expected tipster payload to be present")
	}
	if response.Tipster.DisplayName != "Alvin Pro" {
		t.Fatalf("expected tipster display name Alvin Pro, got %q", response.Tipster.DisplayName)
	}
}

func TestServiceRegisterCreatesUserAndSession(t *testing.T) {
	t.Parallel()

	challengeID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getChallenge: &OTPChallenge{
			ID:          challengeID,
			Phone:       "+255712345678",
			OTPHash:     "hashed-123456",
			Purpose:     PurposeSignup,
			Attempts:    0,
			MaxAttempts: 5,
			ExpiresAt:   now.Add(5 * time.Minute),
			CreatedAt:   now,
		},
	}
	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	ids := []uuid.UUID{userID, sessionID}
	service.newUUID = func() (uuid.UUID, error) {
		id := ids[0]
		ids = ids[1:]
		return id, nil
	}
	service.hashOTP = func(code, phone string, purpose OTPPurpose) string {
		_ = phone
		_ = purpose
		return "hashed-" + code
	}
	service.hashSessionToken = func(token string) string { return "session-hash-" + token }
	service.generateRefreshToken = func() (string, error) { return "raw-refresh-token", nil }
	service.generateAccessToken = func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		_ = userID
		_ = sessionID
		return "access-jwt", now.Add(10 * time.Minute), nil
	}

	response, err := service.Register(context.Background(), RegisterRequest{
		PhoneNumber: "+255712345678",
		Code:        "123456",
		Username:    "alvin",
	}, "Go-http-client/1.1", "127.0.0.1:12345")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if store.insertedUser.ID != userID {
		t.Fatalf("expected inserted user ID %s, got %s", userID, store.insertedUser.ID)
	}
	if store.insertedUser.Username != "alvin" {
		t.Fatalf("expected username alvin, got %q", store.insertedUser.Username)
	}
	if store.insertedSession.ID != sessionID {
		t.Fatalf("expected inserted session ID %s, got %s", sessionID, store.insertedSession.ID)
	}
	if store.consumedID != challengeID {
		t.Fatalf("expected consumed challenge ID %s, got %s", challengeID, store.consumedID)
	}
	if response.User.Username != "alvin" {
		t.Fatalf("expected response username alvin, got %q", response.User.Username)
	}
	if response.AccessToken != "access-jwt" {
		t.Fatalf("expected access token in response, got %q", response.AccessToken)
	}
	if response.RefreshToken != "raw-refresh-token" {
		t.Fatalf("expected refresh token in response, got %q", response.RefreshToken)
	}
}

func TestServiceRefreshRotatesSession(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getSession: &Session{
			ID:           sessionID,
			UserID:       userID,
			TokenHash:    "session-hash-old-refresh-token",
			LastActiveAt: now.Add(-5 * time.Minute),
			ExpiresAt:    now.Add(time.Hour),
			CreatedAt:    now.Add(-time.Hour),
		},
		getUserByID: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Status:        UserStatusActive,
			CreatedAt:     now.Add(-time.Hour),
			UpdatedAt:     now.Add(-time.Hour),
		},
	}

	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	service.hashSessionToken = func(token string) string { return "session-hash-" + token }
	service.generateRefreshToken = func() (string, error) { return "new-refresh-token", nil }
	service.generateAccessToken = func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		_ = userID
		_ = sessionID
		return "new-access-jwt", now.Add(10 * time.Minute), nil
	}

	response, err := service.Refresh(context.Background(), RefreshRequest{
		RefreshToken: "old-refresh-token",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if store.updatedSessionID != sessionID {
		t.Fatalf("expected updated session ID %s, got %s", sessionID, store.updatedSessionID)
	}
	if store.updatedSessionTokenHash != "session-hash-new-refresh-token" {
		t.Fatalf("expected rotated refresh token hash, got %q", store.updatedSessionTokenHash)
	}
	if response.AccessToken != "new-access-jwt" {
		t.Fatalf("expected access token in response, got %q", response.AccessToken)
	}
	if response.RefreshToken != "new-refresh-token" {
		t.Fatalf("expected refresh token in response, got %q", response.RefreshToken)
	}
}

func TestServiceLogoutAllRevokesUserSessions(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getUserByID: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Status:        UserStatusActive,
			CreatedAt:     now.Add(-time.Hour),
			UpdatedAt:     now.Add(-time.Hour),
		},
	}

	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }

	if err := service.LogoutAllForUser(context.Background(), userID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if store.revokedAllSessionsUserID != userID {
		t.Fatalf("expected revoke-all to target user %s, got %s", userID, store.revokedAllSessionsUserID)
	}
}

func TestServiceGetAuthStateReturnsSessionBootstrapData(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getUserByID: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Status:        UserStatusActive,
			CreatedAt:     now.Add(-time.Hour),
			UpdatedAt:     now.Add(-time.Hour),
		},
	}

	service := newTestService(store, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }

	response, err := service.GetAuthState(context.Background(), AccessTokenClaims{
		UserID:    userID,
		SessionID: sessionID,
		IssuedAt:  now,
		ExpiresAt: now.Add(10 * time.Minute),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !response.Authenticated {
		t.Fatal("expected authenticated to be true")
	}
	if response.SessionID != sessionID.String() {
		t.Fatalf("expected session ID %s, got %s", sessionID, response.SessionID)
	}
	if response.User.ID != userID.String() {
		t.Fatalf("expected user ID %s, got %s", userID, response.User.ID)
	}
	if response.User.Username != "alvin" {
		t.Fatalf("expected username alvin, got %q", response.User.Username)
	}
}
