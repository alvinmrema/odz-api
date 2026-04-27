package adminauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	store                Store
	dispatcher           LoginOTPDispatcher
	otpSecret            string
	sessionSecret        string
	accessTokenSecret    string
	accessTokenTTL       time.Duration
	refreshTokenTTL      time.Duration
	loginChallengeTTL    time.Duration
	maxPasswordAttempts  int
	now                  func() time.Time
	newUUID              func() (uuid.UUID, error)
	generateOTP          func() (string, error)
	generateRefreshToken func() (string, error)
	hashLoginCode        func(code string, adminID uuid.UUID, email string, purpose ChallengePurpose) string
	hashSessionToken     func(token string) string
	generateAccessToken  func(adminID, sessionID uuid.UUID, now time.Time) (string, time.Time, error)
	parseAccessToken     func(token string, now time.Time) (*AccessTokenClaims, error)
}

func NewService(
	store Store,
	dispatcher LoginOTPDispatcher,
	otpSecret,
	sessionSecret,
	accessTokenSecret string,
	accessTokenTTL,
	refreshTokenTTL,
	loginChallengeTTL time.Duration,
	maxPasswordAttempts int,
) *Service {
	service := &Service{
		store:                store,
		dispatcher:           dispatcher,
		otpSecret:            otpSecret,
		sessionSecret:        sessionSecret,
		accessTokenSecret:    accessTokenSecret,
		accessTokenTTL:       accessTokenTTL,
		refreshTokenTTL:      refreshTokenTTL,
		loginChallengeTTL:    loginChallengeTTL,
		maxPasswordAttempts:  maxPasswordAttempts,
		now:                  time.Now,
		newUUID:              uuid.NewV7,
		generateOTP:          generateOTP,
		generateRefreshToken: generateSessionToken,
		hashLoginCode: func(code string, adminID uuid.UUID, email string, purpose ChallengePurpose) string {
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s:%s:%s", code, adminID.String(), email, purpose, otpSecret)))
			return hex.EncodeToString(sum[:])
		},
		hashSessionToken: func(token string) string {
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s", token, sessionSecret)))
			return hex.EncodeToString(sum[:])
		},
	}

	service.generateAccessToken = func(adminID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		return generateAccessToken(accessTokenSecret, accessTokenTTL, adminID, sessionID, now)
	}
	service.parseAccessToken = func(token string, now time.Time) (*AccessTokenClaims, error) {
		return parseAccessToken(accessTokenSecret, token, now)
	}

	return service
}

func (s *Service) RequestLoginOTP(ctx context.Context, req LoginRequest, userAgent, ipAddress string) (LoginChallengeResponse, error) {
	email := normalizeEmail(req.Email)
	admin, err := s.store.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			if auditErr := s.recordAudit(ctx, nil, "auth.login.failed", "admin", nil, map[string]any{
				"email":  email,
				"reason": "admin_not_found",
			}, userAgent, ipAddress); auditErr != nil {
				return LoginChallengeResponse{}, auditErr
			}
			return LoginChallengeResponse{}, ErrInvalidCredentials
		}
		return LoginChallengeResponse{}, err
	}

	switch admin.Status {
	case StatusSuspended:
		if auditErr := s.recordAudit(ctx, &admin.ID, "auth.login.denied", "admin", &admin.ID, map[string]any{
			"reason": "suspended",
		}, userAgent, ipAddress); auditErr != nil {
			return LoginChallengeResponse{}, auditErr
		}
		return LoginChallengeResponse{}, ErrAdminSuspended
	case StatusLocked:
		if auditErr := s.recordAudit(ctx, &admin.ID, "auth.login.denied", "admin", &admin.ID, map[string]any{
			"reason": "locked",
		}, userAgent, ipAddress); auditErr != nil {
			return LoginChallengeResponse{}, auditErr
		}
		return LoginChallengeResponse{}, ErrAdminLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		status, recordErr := s.store.RecordFailedPasswordAttempt(ctx, admin.ID, s.maxPasswordAttempts, s.now().UTC())
		if recordErr != nil {
			return LoginChallengeResponse{}, recordErr
		}
		action := "auth.login.failed"
		reason := "invalid_password"
		if status == StatusLocked {
			action = "auth.login.locked"
			reason = "max_password_attempts_exceeded"
		}
		if auditErr := s.recordAudit(ctx, &admin.ID, action, "admin", &admin.ID, map[string]any{
			"reason": reason,
			"email":  email,
		}, userAgent, ipAddress); auditErr != nil {
			return LoginChallengeResponse{}, auditErr
		}
		if status == StatusLocked {
			return LoginChallengeResponse{}, ErrAdminLocked
		}
		return LoginChallengeResponse{}, ErrInvalidCredentials
	}

	challengeID, err := s.newUUID()
	if err != nil {
		return LoginChallengeResponse{}, err
	}

	now := s.now().UTC()
	code, err := s.generateOTP()
	if err != nil {
		return LoginChallengeResponse{}, err
	}

	challenge := LoginChallenge{
		ID:          challengeID,
		AdminID:     admin.ID,
		Email:       email,
		CodeHash:    s.hashLoginCode(code, admin.ID, email, PurposeLogin),
		Purpose:     PurposeLogin,
		Attempts:    0,
		MaxAttempts: 5,
		ExpiresAt:   now.Add(s.loginChallengeTTL),
		CreatedAt:   now,
	}

	if err := s.store.UpsertLoginChallenge(ctx, challenge); err != nil {
		return LoginChallengeResponse{}, err
	}

	if err := s.dispatcher.DispatchLoginOTP(ctx, LoginOTPDispatchPayload{
		Email:     email,
		Code:      code,
		ExpiresAt: challenge.ExpiresAt,
	}); err != nil {
		return LoginChallengeResponse{}, err
	}

	if err := s.recordAudit(ctx, &admin.ID, "auth.login.challenge_requested", "admin", &admin.ID, map[string]any{
		"email": email,
	}, userAgent, ipAddress); err != nil {
		return LoginChallengeResponse{}, err
	}

	return LoginChallengeResponse{
		Message:   "Admin login code sent successfully",
		Email:     email,
		ExpiresAt: challenge.ExpiresAt,
	}, nil
}

func (s *Service) VerifyLoginOTP(ctx context.Context, req VerifyLoginRequest, userAgent, ipAddress string) (AuthResponse, error) {
	email := normalizeEmail(req.Email)
	admin, err := s.store.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			if auditErr := s.recordAudit(ctx, nil, "auth.login.verify_failed", "admin", nil, map[string]any{
				"email":  email,
				"reason": "admin_not_found",
			}, userAgent, ipAddress); auditErr != nil {
				return AuthResponse{}, auditErr
			}
			return AuthResponse{}, ErrInvalidCredentials
		}
		return AuthResponse{}, err
	}

	switch admin.Status {
	case StatusSuspended:
		return AuthResponse{}, ErrAdminSuspended
	case StatusLocked:
		return AuthResponse{}, ErrAdminLocked
	}

	challenge, err := s.validateChallenge(ctx, *admin, req.Code)
	if err != nil {
		if auditErr := s.recordAudit(ctx, &admin.ID, "auth.login.verify_failed", "admin", &admin.ID, map[string]any{
			"email":  email,
			"reason": err.Error(),
		}, userAgent, ipAddress); auditErr != nil {
			return AuthResponse{}, auditErr
		}
		return AuthResponse{}, err
	}

	now := s.now().UTC()
	response, err := s.issueSession(ctx, *admin, userAgent, ipAddress, now)
	if err != nil {
		return AuthResponse{}, err
	}

	if err := s.store.ConsumeLoginChallenge(ctx, challenge.ID, now); err != nil {
		return AuthResponse{}, err
	}
	if err := s.store.UpdateLastLogin(ctx, admin.ID, now); err != nil {
		return AuthResponse{}, err
	}
	if err := s.recordAudit(ctx, &admin.ID, "auth.login.succeeded", "admin", &admin.ID, map[string]any{
		"email": email,
	}, userAgent, ipAddress); err != nil {
		return AuthResponse{}, err
	}

	return response, nil
}

func (s *Service) Refresh(ctx context.Context, req RefreshRequest, userAgent, ipAddress string) (AuthResponse, error) {
	now := s.now().UTC()
	session, err := s.store.GetSessionByTokenHash(ctx, s.hashSessionToken(req.RefreshToken))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuthResponse{}, ErrInvalidRefreshToken
		}
		return AuthResponse{}, err
	}

	if session.Revoked {
		return AuthResponse{}, ErrInvalidRefreshToken
	}
	if !now.Before(session.ExpiresAt) {
		return AuthResponse{}, ErrExpiredSession
	}

	admin, err := s.store.GetByID(ctx, session.AdminID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuthResponse{}, ErrInvalidRefreshToken
		}
		return AuthResponse{}, err
	}
	switch admin.Status {
	case StatusSuspended:
		return AuthResponse{}, ErrAdminSuspended
	case StatusLocked:
		return AuthResponse{}, ErrAdminLocked
	}

	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		return AuthResponse{}, err
	}

	refreshExpiresAt := now.Add(s.refreshTokenTTL)
	if err := s.store.UpdateSession(ctx, session.ID, s.hashSessionToken(refreshToken), now, refreshExpiresAt); err != nil {
		return AuthResponse{}, err
	}

	accessToken, accessExpiresAt, err := s.generateAccessToken(admin.ID, session.ID, now)
	if err != nil {
		return AuthResponse{}, err
	}

	if err := s.recordAudit(ctx, &admin.ID, "auth.session.refreshed", "admin_session", &session.ID, nil, userAgent, ipAddress); err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshExpiresAt,
		Admin:                 authenticatedAdmin(*admin),
	}, nil
}

func (s *Service) Logout(ctx context.Context, req LogoutRequest, userAgent, ipAddress string) error {
	session, err := s.store.GetSessionByTokenHash(ctx, s.hashSessionToken(req.RefreshToken))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidRefreshToken
		}
		return err
	}
	if session.Revoked {
		return nil
	}

	if err := s.store.RevokeSessionByTokenHash(ctx, s.hashSessionToken(req.RefreshToken)); err != nil {
		return err
	}

	return s.recordAudit(ctx, &session.AdminID, "auth.logout", "admin_session", &session.ID, nil, userAgent, ipAddress)
}

func (s *Service) LogoutAll(ctx context.Context, adminID uuid.UUID, userAgent, ipAddress string) error {
	admin, err := s.store.GetByID(ctx, adminID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidAccessToken
		}
		return err
	}
	switch admin.Status {
	case StatusSuspended:
		return ErrAdminSuspended
	case StatusLocked:
		return ErrAdminLocked
	}

	if err := s.store.RevokeAllSessionsByAdminID(ctx, adminID); err != nil {
		return err
	}

	return s.recordAudit(ctx, &adminID, "auth.logout_all", "admin", &adminID, nil, userAgent, ipAddress)
}

func (s *Service) AuthenticateAccessToken(token string) (*AccessTokenClaims, error) {
	return s.parseAccessToken(token, s.now().UTC())
}

func (s *Service) GetAuthenticatedAdmin(ctx context.Context, adminID uuid.UUID) (AuthenticatedAdmin, error) {
	admin, err := s.store.GetByID(ctx, adminID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuthenticatedAdmin{}, ErrInvalidAccessToken
		}
		return AuthenticatedAdmin{}, err
	}

	switch admin.Status {
	case StatusSuspended:
		return AuthenticatedAdmin{}, ErrAdminSuspended
	case StatusLocked:
		return AuthenticatedAdmin{}, ErrAdminLocked
	}

	return authenticatedAdmin(*admin), nil
}

func (s *Service) GetAuthState(ctx context.Context, claims AccessTokenClaims) (AdminMeResponse, error) {
	admin, err := s.GetAuthenticatedAdmin(ctx, claims.AdminID)
	if err != nil {
		return AdminMeResponse{}, err
	}

	return AdminMeResponse{
		Authenticated:        true,
		SessionID:            claims.SessionID.String(),
		AccessTokenIssuedAt:  claims.IssuedAt,
		AccessTokenExpiresAt: claims.ExpiresAt,
		Admin:                admin,
	}, nil
}

func (s *Service) validateChallenge(ctx context.Context, admin Admin, code string) (*LoginChallenge, error) {
	challenge, err := s.store.GetLoginChallengeByAdminIDAndPurpose(ctx, admin.ID, PurposeLogin)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidLoginCode
		}
		return nil, err
	}

	now := s.now().UTC()
	if challenge.ConsumedAt != nil {
		return nil, ErrConsumedLoginCode
	}
	if now.After(challenge.ExpiresAt) {
		return nil, ErrExpiredLoginCode
	}
	if challenge.Attempts >= challenge.MaxAttempts {
		return nil, ErrLoginAttemptsExceeded
	}
	if s.hashLoginCode(code, admin.ID, admin.Email, challenge.Purpose) != challenge.CodeHash {
		if err := s.store.IncrementChallengeAttempts(ctx, challenge.ID); err != nil {
			return nil, err
		}
		return nil, ErrInvalidLoginCode
	}

	return challenge, nil
}

func (s *Service) issueSession(ctx context.Context, admin Admin, deviceInfo, ipAddress string, now time.Time) (AuthResponse, error) {
	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		return AuthResponse{}, err
	}

	sessionID, err := s.newUUID()
	if err != nil {
		return AuthResponse{}, err
	}

	var sessionDeviceInfo *string
	if deviceInfo != "" {
		sessionDeviceInfo = &deviceInfo
	}
	var sessionIPAddress *string
	if ipAddress != "" {
		sessionIPAddress = &ipAddress
	}

	refreshExpiresAt := now.Add(s.refreshTokenTTL)
	session := Session{
		ID:           sessionID,
		AdminID:      admin.ID,
		TokenHash:    s.hashSessionToken(refreshToken),
		DeviceInfo:   sessionDeviceInfo,
		IPAddress:    sessionIPAddress,
		Revoked:      false,
		LastActiveAt: now,
		ExpiresAt:    refreshExpiresAt,
		CreatedAt:    now,
	}

	if err := s.store.InsertSession(ctx, session); err != nil {
		return AuthResponse{}, err
	}

	accessToken, accessExpiresAt, err := s.generateAccessToken(admin.ID, session.ID, now)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshExpiresAt,
		Admin:                 authenticatedAdmin(admin),
	}, nil
}

func (s *Service) recordAudit(
	ctx context.Context,
	adminID *uuid.UUID,
	action string,
	resourceType string,
	resourceID *uuid.UUID,
	details map[string]any,
	userAgent,
	ipAddress string,
) error {
	auditID, err := s.newUUID()
	if err != nil {
		return err
	}

	var encodedDetails *string
	if details != nil {
		payload, err := json.Marshal(details)
		if err != nil {
			return err
		}
		detailsString := string(payload)
		encodedDetails = &detailsString
	}

	var auditUserAgent *string
	if userAgent != "" {
		auditUserAgent = &userAgent
	}
	var auditIPAddress *string
	if ipAddress != "" {
		auditIPAddress = &ipAddress
	}

	return s.store.InsertAuditLog(ctx, AuditLog{
		ID:           auditID,
		AdminID:      adminID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      encodedDetails,
		IPAddress:    auditIPAddress,
		UserAgent:    auditUserAgent,
		CreatedAt:    s.now().UTC(),
	})
}

func authenticatedAdmin(admin Admin) AuthenticatedAdmin {
	return AuthenticatedAdmin{
		ID:     admin.ID.String(),
		Email:  admin.Email,
		Status: string(admin.Status),
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func generateOTP() (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(otpDigits)), nil)

	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("failed to generate admin OTP: %w", err)
	}

	return fmt.Sprintf("%0*d", otpDigits, n), nil
}

func generateSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("failed to generate admin session token: %w", err)
	}

	return hex.EncodeToString(buf), nil
}
