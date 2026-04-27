package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store                Store
	dispatcher           OTPDispatcher
	emailSender          EmailVerificationSender
	otpSecret            string
	sessionSecret        string
	accessTokenSecret    string
	accessTokenTTL       time.Duration
	refreshTokenTTL      time.Duration
	now                  func() time.Time
	newUUID              func() (uuid.UUID, error)
	generateOTP          func() (string, error)
	generateRefreshToken func() (string, error)
	hashOTP              func(code, phone string, purpose OTPPurpose) string
	hashSessionToken     func(token string) string
	generateAccessToken  func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error)
	parseAccessToken     func(token string, now time.Time) (*AccessTokenClaims, error)
}

func NewService(
	store Store,
	dispatcher OTPDispatcher,
	emailSender EmailVerificationSender,
	otpSecret,
	sessionSecret,
	accessTokenSecret string,
	accessTokenTTL,
	refreshTokenTTL time.Duration,
) *Service {
	service := &Service{
		store:                store,
		dispatcher:           dispatcher,
		emailSender:          emailSender,
		otpSecret:            otpSecret,
		sessionSecret:        sessionSecret,
		accessTokenSecret:    accessTokenSecret,
		accessTokenTTL:       accessTokenTTL,
		refreshTokenTTL:      refreshTokenTTL,
		now:                  time.Now,
		newUUID:              uuid.NewV7,
		generateOTP:          generateOTP,
		generateRefreshToken: generateSessionToken,
		hashOTP: func(code, phone string, purpose OTPPurpose) string {
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s:%s", code, phone, purpose, otpSecret)))
			return hex.EncodeToString(sum[:])
		},
		hashSessionToken: func(token string) string {
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s", token, sessionSecret)))
			return hex.EncodeToString(sum[:])
		},
	}

	service.generateAccessToken = func(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
		return generateAccessToken(accessTokenSecret, accessTokenTTL, userID, sessionID, now)
	}
	service.parseAccessToken = func(token string, now time.Time) (*AccessTokenClaims, error) {
		return parseAccessToken(accessTokenSecret, token, now)
	}

	return service
}

func (s *Service) RequestOTP(ctx context.Context, req RequestOTPRequest) (RequestOTPResponse, error) {
	id, err := s.newUUID()
	if err != nil {
		return RequestOTPResponse{}, err
	}

	now := s.now().UTC()
	code, err := s.generateOTP()
	if err != nil {
		return RequestOTPResponse{}, err
	}

	challenge := OTPChallenge{
		ID:          id,
		Phone:       req.PhoneNumber,
		OTPHash:     s.hashOTP(code, req.PhoneNumber, req.Purpose),
		Purpose:     req.Purpose,
		Attempts:    0,
		MaxAttempts: 5,
		CreatedAt:   now,
		ExpiresAt:   now.Add(5 * time.Minute),
	}

	if err := s.store.Insert(ctx, challenge); err != nil {
		return RequestOTPResponse{}, err
	}

	if err := s.dispatcher.DispatchOTP(ctx, OTPDispatchPayload{
		Phone:     req.PhoneNumber,
		Code:      code,
		Purpose:   challenge.Purpose,
		ExpiresAt: challenge.ExpiresAt,
	}); err != nil {
		return RequestOTPResponse{}, err
	}

	return RequestOTPResponse{
		Message:     "OTP sent successfully",
		PhoneNumber: challenge.Phone,
		ExpiresAt:   challenge.ExpiresAt,
	}, nil
}

func (s *Service) RequestEmailVerification(ctx context.Context, userID uuid.UUID) (RequestEmailVerificationResponse, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return RequestEmailVerificationResponse{}, ErrInvalidAccessToken
		}
		return RequestEmailVerificationResponse{}, err
	}
	if user.Status == UserStatusSuspended {
		return RequestEmailVerificationResponse{}, ErrSuspendedUser
	}
	if user.Email == nil || *user.Email == "" {
		return RequestEmailVerificationResponse{}, ErrEmailRequired
	}
	if user.EmailVerified {
		return RequestEmailVerificationResponse{}, ErrEmailAlreadyVerified
	}

	id, err := s.newUUID()
	if err != nil {
		return RequestEmailVerificationResponse{}, err
	}

	now := s.now().UTC()
	code, err := s.generateOTP()
	if err != nil {
		return RequestEmailVerificationResponse{}, err
	}

	verification := EmailVerification{
		ID:        id,
		UserID:    user.ID,
		TokenHash: s.hashEmailVerificationCode(code, user.ID, *user.Email),
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now,
	}

	if err := s.store.UpsertEmailVerification(ctx, verification); err != nil {
		return RequestEmailVerificationResponse{}, err
	}

	if err := s.emailSender.DispatchEmailVerification(ctx, EmailVerificationPayload{
		Email:     *user.Email,
		Code:      code,
		ExpiresAt: verification.ExpiresAt,
	}); err != nil {
		return RequestEmailVerificationResponse{}, err
	}

	return RequestEmailVerificationResponse{
		Message:   "Email verification code sent successfully",
		Email:     *user.Email,
		ExpiresAt: verification.ExpiresAt,
	}, nil
}

func (s *Service) VerifyOTP(ctx context.Context, req VerifyOTPRequest, deviceInfo, ipAddress string) (AuthResponse, error) {
	challenge, err := s.validateChallenge(ctx, req.PhoneNumber, req.Code, PurposeLogin)
	if err != nil {
		return AuthResponse{}, err
	}

	user, err := s.store.GetUserByPhone(ctx, req.PhoneNumber)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuthResponse{}, ErrRegistrationRequired
		}
		return AuthResponse{}, err
	}
	if user.Status == UserStatusSuspended {
		return AuthResponse{}, ErrSuspendedUser
	}

	now := s.now().UTC()
	if !user.PhoneVerified {
		if err := s.store.MarkUserPhoneVerified(ctx, user.ID, now); err != nil {
			return AuthResponse{}, err
		}
		user.PhoneVerified = true
	}

	response, err := s.issueSession(ctx, *user, deviceInfo, ipAddress, now)
	if err != nil {
		return AuthResponse{}, err
	}

	if err := s.store.ConsumeChallenge(ctx, challenge.ID, now); err != nil {
		return AuthResponse{}, err
	}

	return response, nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest, deviceInfo, ipAddress string) (AuthResponse, error) {
	challenge, err := s.validateChallenge(ctx, req.PhoneNumber, req.Code, PurposeSignup)
	if err != nil {
		return AuthResponse{}, err
	}

	existingUser, err := s.store.GetUserByPhone(ctx, req.PhoneNumber)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return AuthResponse{}, err
	}
	if existingUser != nil {
		return AuthResponse{}, ErrUserAlreadyExists
	}

	now := s.now().UTC()
	user, err := s.createUser(ctx, req.PhoneNumber, req.Username, now)
	if err != nil {
		return AuthResponse{}, err
	}

	response, err := s.issueSession(ctx, *user, deviceInfo, ipAddress, now)
	if err != nil {
		return AuthResponse{}, err
	}

	if err := s.store.ConsumeChallenge(ctx, challenge.ID, now); err != nil {
		return AuthResponse{}, err
	}

	return response, nil
}

func (s *Service) Refresh(ctx context.Context, req RefreshRequest) (AuthResponse, error) {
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

	user, err := s.store.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuthResponse{}, ErrInvalidRefreshToken
		}
		return AuthResponse{}, err
	}
	if user.Status == UserStatusSuspended {
		return AuthResponse{}, ErrSuspendedUser
	}

	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		return AuthResponse{}, err
	}

	refreshExpiresAt := now.Add(s.refreshTokenTTL)
	if err := s.store.UpdateSession(
		ctx,
		session.ID,
		s.hashSessionToken(refreshToken),
		now,
		refreshExpiresAt,
	); err != nil {
		return AuthResponse{}, err
	}

	accessToken, accessExpiresAt, err := s.generateAccessToken(user.ID, session.ID, now)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshExpiresAt,
		User:                  authenticatedUser(*user),
	}, nil
}

func (s *Service) AuthenticateAccessToken(token string) (*AccessTokenClaims, error) {
	return s.parseAccessToken(token, s.now().UTC())
}

func (s *Service) VerifyEmail(ctx context.Context, userID uuid.UUID, req VerifyEmailRequest) (VerifyEmailResponse, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return VerifyEmailResponse{}, ErrInvalidAccessToken
		}
		return VerifyEmailResponse{}, err
	}
	if user.Status == UserStatusSuspended {
		return VerifyEmailResponse{}, ErrSuspendedUser
	}
	if user.Email == nil || *user.Email == "" {
		return VerifyEmailResponse{}, ErrEmailRequired
	}
	if user.EmailVerified {
		return VerifyEmailResponse{}, ErrEmailAlreadyVerified
	}

	verification, err := s.store.GetEmailVerificationByUserID(ctx, user.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return VerifyEmailResponse{}, ErrInvalidEmailVerificationCode
		}
		return VerifyEmailResponse{}, err
	}

	now := s.now().UTC()
	if verification.ConsumedAt != nil {
		return VerifyEmailResponse{}, ErrConsumedEmailVerificationCode
	}
	if now.After(verification.ExpiresAt) {
		return VerifyEmailResponse{}, ErrExpiredEmailVerificationCode
	}
	if s.hashEmailVerificationCode(req.Code, user.ID, *user.Email) != verification.TokenHash {
		return VerifyEmailResponse{}, ErrInvalidEmailVerificationCode
	}

	if err := s.store.MarkUserEmailVerified(ctx, user.ID, now); err != nil {
		return VerifyEmailResponse{}, err
	}
	if err := s.store.ConsumeEmailVerification(ctx, verification.ID, now); err != nil {
		return VerifyEmailResponse{}, err
	}

	return VerifyEmailResponse{
		Message:       "Email verified successfully",
		Email:         *user.Email,
		EmailVerified: true,
	}, nil
}

func (s *Service) Logout(ctx context.Context, req LogoutRequest) error {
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

	return s.store.RevokeSessionByTokenHash(ctx, s.hashSessionToken(req.RefreshToken))
}

func (s *Service) LogoutAllForUser(ctx context.Context, userID uuid.UUID) error {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidAccessToken
		}
		return err
	}
	if user.Status == UserStatusSuspended {
		return ErrSuspendedUser
	}

	return s.store.RevokeAllSessionsByUserID(ctx, userID)
}

func (s *Service) GetAuthenticatedUser(ctx context.Context, userID uuid.UUID) (AuthenticatedUser, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuthenticatedUser{}, ErrInvalidAccessToken
		}
		return AuthenticatedUser{}, err
	}
	if user.Status == UserStatusSuspended {
		return AuthenticatedUser{}, ErrSuspendedUser
	}

	return authenticatedUser(*user), nil
}

func (s *Service) GetAuthState(ctx context.Context, claims AccessTokenClaims) (AuthMeResponse, error) {
	user, err := s.GetAuthenticatedUser(ctx, claims.UserID)
	if err != nil {
		return AuthMeResponse{}, err
	}

	var (
		isTipster                bool
		canAccessTipsterFeatures bool
		tipster                  *AuthenticatedTipster
	)

	profile, err := s.store.GetTipsterProfileByUserID(ctx, claims.UserID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return AuthMeResponse{}, err
	}
	if profile != nil {
		isTipster = true
		tipster = authenticatedTipster(*profile)
		canAccessTipsterFeatures = user.EmailVerified && profile.Status == TipsterStatusActive
	}

	return AuthMeResponse{
		Authenticated:            true,
		SessionID:                claims.SessionID.String(),
		AccessTokenIssuedAt:      claims.IssuedAt,
		AccessTokenExpiresAt:     claims.ExpiresAt,
		User:                     user,
		IsTipster:                isTipster,
		CanAccessTipsterFeatures: canAccessTipsterFeatures,
		Tipster:                  tipster,
	}, nil
}

func (s *Service) createUser(ctx context.Context, phone, username string, now time.Time) (*User, error) {
	userID, err := s.newUUID()
	if err != nil {
		return nil, err
	}

	user := User{
		ID:            userID,
		Username:      username,
		Phone:         phone,
		PhoneVerified: true,
		EmailVerified: false,
		Status:        UserStatusActive,
		LastLoginAt:   &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.store.InsertUser(ctx, user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *Service) validateChallenge(ctx context.Context, phone, code string, purpose OTPPurpose) (*OTPChallenge, error) {
	challenge, err := s.store.GetByPhoneAndPurpose(ctx, phone, purpose)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidOTP
		}
		return nil, err
	}

	now := s.now().UTC()
	if challenge.ConsumedAt != nil {
		return nil, ErrConsumedOTP
	}
	if now.After(challenge.ExpiresAt) {
		return nil, ErrExpiredOTP
	}
	if challenge.Attempts >= challenge.MaxAttempts {
		return nil, ErrAttemptsExceeded
	}
	if s.hashOTP(code, phone, challenge.Purpose) != challenge.OTPHash {
		if err := s.store.IncrementAttempts(ctx, challenge.ID); err != nil {
			return nil, err
		}
		return nil, ErrInvalidOTP
	}

	return challenge, nil
}

func (s *Service) issueSession(ctx context.Context, user User, deviceInfo, ipAddress string, now time.Time) (AuthResponse, error) {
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
		UserID:       user.ID,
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

	accessToken, accessExpiresAt, err := s.generateAccessToken(user.ID, session.ID, now)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshExpiresAt,
		User:                  authenticatedUser(user),
	}, nil
}

func authenticatedUser(user User) AuthenticatedUser {
	return AuthenticatedUser{
		ID:            user.ID.String(),
		Username:      user.Username,
		Phone:         user.Phone,
		PhoneVerified: user.PhoneVerified,
		Email:         user.Email,
		EmailVerified: user.EmailVerified,
		Status:        string(user.Status),
	}
}

func authenticatedTipster(profile TipsterProfile) *AuthenticatedTipster {
	return &AuthenticatedTipster{
		DisplayName:  profile.DisplayName,
		Bio:          profile.Bio,
		CategorySlug: profile.CategorySlug,
		Verified:     profile.Verified,
		Status:       string(profile.Status),
	}
}

func (s *Service) hashEmailVerificationCode(code string, userID uuid.UUID, email string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s:%s", code, userID.String(), email, s.otpSecret)))
	return hex.EncodeToString(sum[:])
}

func generateOTP() (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(otpDigits)), nil)

	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}

	return fmt.Sprintf("%0*d", otpDigits, n), nil
}

func generateSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("failed to generate session token: %w", err)
	}

	return hex.EncodeToString(buf), nil
}
