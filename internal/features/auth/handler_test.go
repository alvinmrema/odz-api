package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/alvinmrema/odz-api/internal/httpbase"
)

func newTestHandler(service *Service) *Handler {
	base := httpbase.New(
		zap.NewNop().Sugar(),
		validator.New(validator.WithRequiredStructEnabled()),
	)
	return NewHandler(base, service)
}

func TestHandlerRequestOTP(t *testing.T) {
	t.Parallel()

	store := &fakeOTPStore{}
	dispatcher := &fakeOTPDispatcher{}
	expectedNow := time.Date(2026, time.March, 26, 10, 30, 0, 0, time.UTC)

	service := newTestService(store, dispatcher, &fakeEmailVerificationSender{})
	service.newUUID = func() (uuid.UUID, error) { return uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"), nil }
	service.now = func() time.Time { return expectedNow }
	service.generateOTP = func() (string, error) { return "123456", nil }

	handler := newTestHandler(service)

	body := bytes.NewBufferString(`{"phone_number":"+255712345678","purpose":"login"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/request", body)
	rec := httptest.NewRecorder()

	handler.RequestOTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data, ok := payload["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected response envelope data object, got %#v", payload["data"])
	}

	if _, exists := data["hash"]; exists {
		t.Fatal("expected OTP hash to be omitted from API response")
	}
	if _, exists := data["otp_code"]; exists {
		t.Fatal("expected raw OTP to be omitted from API response")
	}
	if data["phone_number"] != "+255712345678" {
		t.Fatalf("expected phone number in response, got %#v", data["phone_number"])
	}
}

func TestHandlerVerifyOTP(t *testing.T) {
	t.Parallel()

	challengeID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)
	store := &fakeOTPStore{
		getChallenge: &OTPChallenge{
			ID:          challengeID,
			Phone:       "+255712345678",
			OTPHash:     "hashed-123456",
			Purpose:     PurposeLogin,
			Attempts:    0,
			MaxAttempts: 5,
			ExpiresAt:   now.Add(5 * time.Minute),
			CreatedAt:   now,
		},
		getUser: &User{
			ID:            uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4"),
			Username:      "existing_user",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Status:        UserStatusActive,
			CreatedAt:     now.Add(-time.Hour),
			UpdatedAt:     now.Add(-time.Hour),
		},
	}
	dispatcher := &fakeOTPDispatcher{}
	service := newTestService(store, dispatcher, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	ids := []uuid.UUID{
		uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5"),
	}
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
	service.hashSessionToken = func(token string) string { return "hashed-session-" + token }
	service.generateRefreshToken = func() (string, error) { return "refresh-token", nil }
	service.generateAccessToken = func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		_ = userID
		_ = sessionID
		return "access-jwt", now.Add(10 * time.Minute), nil
	}

	handler := newTestHandler(service)

	body := bytes.NewBufferString(`{"phone_number":"+255712345678","code":"123456"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/verify", body)
	rec := httptest.NewRecorder()

	handler.VerifyOTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data, ok := payload["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected response envelope data object, got %#v", payload["data"])
	}

	if data["access_token"] != "access-jwt" {
		t.Fatalf("expected access token in response, got %#v", data["access_token"])
	}
	if data["refresh_token"] != "refresh-token" {
		t.Fatalf("expected refresh token in response, got %#v", data["refresh_token"])
	}

	user, ok := data["user"].(map[string]any)
	if !ok {
		t.Fatalf("expected user payload, got %#v", data["user"])
	}
	if user["phone"] != "+255712345678" {
		t.Fatalf("expected user phone in response, got %#v", user["phone"])
	}
}

func TestHandlerVerifyOTPMapsRegistrationRequiredToConflict(t *testing.T) {
	t.Parallel()

	challengeID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)
	store := &fakeOTPStore{
		getChallenge: &OTPChallenge{
			ID:          challengeID,
			Phone:       "+255712345678",
			OTPHash:     "hashed-expected",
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
		return "hashed-expected"
	}

	handler := newTestHandler(service)

	body := bytes.NewBufferString(`{"phone_number":"+255712345678","code":"123456"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/otp/verify", body)
	rec := httptest.NewRecorder()

	handler.VerifyOTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestHandlerRegister(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)
	store := &fakeOTPStore{
		getChallenge: &OTPChallenge{
			ID:          uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"),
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
	ids := []uuid.UUID{
		uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4"),
		uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5"),
	}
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
	service.hashSessionToken = func(token string) string { return "hashed-session-" + token }
	service.generateRefreshToken = func() (string, error) { return "refresh-token", nil }
	service.generateAccessToken = func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		_ = userID
		_ = sessionID
		return "access-jwt", now.Add(10 * time.Minute), nil
	}

	handler := newTestHandler(service)

	body := bytes.NewBufferString(`{"phone_number":"+255712345678","code":"123456","username":"alvin"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", body)
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data, ok := payload["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected response envelope data object, got %#v", payload["data"])
	}

	if data["access_token"] != "access-jwt" {
		t.Fatalf("expected access token in response, got %#v", data["access_token"])
	}
	if data["refresh_token"] != "refresh-token" {
		t.Fatalf("expected refresh token in response, got %#v", data["refresh_token"])
	}
}

func TestHandlerRefresh(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)

	store := &fakeOTPStore{
		getSession: &Session{
			ID:           sessionID,
			UserID:       userID,
			TokenHash:    "hashed-session-old-refresh-token",
			LastActiveAt: now.Add(-time.Minute),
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
	service.hashSessionToken = func(token string) string { return "hashed-session-" + token }
	service.generateRefreshToken = func() (string, error) { return "new-refresh-token", nil }
	service.generateAccessToken = func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		_ = userID
		_ = sessionID
		return "new-access-jwt", now.Add(10 * time.Minute), nil
	}

	handler := newTestHandler(service)

	body := bytes.NewBufferString(`{"refresh_token":"old-refresh-token"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", body)
	rec := httptest.NewRecorder()

	handler.Refresh(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data := payload["data"].(map[string]any)
	if data["access_token"] != "new-access-jwt" {
		t.Fatalf("expected refreshed access token, got %#v", data["access_token"])
	}
}

func TestHandlerRequestEmailVerification(t *testing.T) {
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
	service.parseAccessToken = func(token string, current time.Time) (*AccessTokenClaims, error) {
		_ = token
		return &AccessTokenClaims{
			UserID:    userID,
			SessionID: uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d6"),
			ExpiresAt: current.Add(10 * time.Minute),
			IssuedAt:  current,
		}, nil
	}

	handler := newTestHandler(service)
	protectedHandler := RequireAccessToken(handler.base, service)(http.HandlerFunc(handler.RequestEmailVerification))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/email/request-verification", nil)
	req.Header.Set("Authorization", "Bearer access-jwt")
	rec := httptest.NewRecorder()

	protectedHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data := payload["data"].(map[string]any)
	if data["email"] != email {
		t.Fatalf("expected email in response, got %#v", data["email"])
	}
	if !emailSender.called {
		t.Fatal("expected email sender to be called")
	}
}

func TestHandlerVerifyEmail(t *testing.T) {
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
	service.parseAccessToken = func(token string, current time.Time) (*AccessTokenClaims, error) {
		_ = token
		return &AccessTokenClaims{
			UserID:    userID,
			SessionID: uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d6"),
			ExpiresAt: current.Add(10 * time.Minute),
			IssuedAt:  current,
		}, nil
	}

	handler := newTestHandler(service)
	protectedHandler := RequireAccessToken(handler.base, service)(http.HandlerFunc(handler.VerifyEmail))

	body := bytes.NewBufferString(`{"code":"123456"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/email/verify", body)
	req.Header.Set("Authorization", "Bearer access-jwt")
	rec := httptest.NewRecorder()

	protectedHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data := payload["data"].(map[string]any)
	if data["email_verified"] != true {
		t.Fatalf("expected email_verified=true, got %#v", data["email_verified"])
	}
}

func TestHandlerMe(t *testing.T) {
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
	service.parseAccessToken = func(token string, current time.Time) (*AccessTokenClaims, error) {
		_ = token
		return &AccessTokenClaims{
			UserID:    userID,
			SessionID: sessionID,
			ExpiresAt: current.Add(10 * time.Minute),
			IssuedAt:  current,
		}, nil
	}

	handler := newTestHandler(service)
	protectedHandler := RequireAccessToken(handler.base, service)(http.HandlerFunc(handler.Me))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer access-jwt")
	rec := httptest.NewRecorder()

	protectedHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data := payload["data"].(map[string]any)
	if data["session_id"] != sessionID.String() {
		t.Fatalf("expected session ID in response, got %#v", data["session_id"])
	}
	if data["authenticated"] != true {
		t.Fatalf("expected authenticated=true, got %#v", data["authenticated"])
	}
	user := data["user"].(map[string]any)
	if user["phone"] != "+255712345678" {
		t.Fatalf("expected phone in nested user response, got %#v", user["phone"])
	}
}

func TestRequireAccessTokenInjectsAuthenticatedClaims(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	sessionID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5")
	now := time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC)

	service := newTestService(&fakeOTPStore{}, &fakeOTPDispatcher{}, &fakeEmailVerificationSender{})
	service.now = func() time.Time { return now }
	service.parseAccessToken = func(token string, current time.Time) (*AccessTokenClaims, error) {
		_ = token
		return &AccessTokenClaims{
			UserID:    userID,
			SessionID: sessionID,
			ExpiresAt: current.Add(10 * time.Minute),
			IssuedAt:  current,
		}, nil
	}

	handler := newTestHandler(service)
	var capturedClaims *AccessTokenClaims
	protected := RequireAccessToken(handler.base, service)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		capturedClaims, err = AuthenticatedClaimsFromContext(r.Context())
		if err != nil {
			t.Fatalf("expected authenticated claims in context, got %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
	req.Header.Set("Authorization", "Bearer access-jwt")
	rec := httptest.NewRecorder()

	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
	if capturedClaims == nil {
		t.Fatal("expected middleware to inject authenticated claims")
	}
	if capturedClaims.UserID != userID {
		t.Fatalf("expected user ID %s, got %s", userID, capturedClaims.UserID)
	}
}
