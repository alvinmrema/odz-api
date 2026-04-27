package auth

import "time"

type RequestOTPResponse struct {
	Message     string    `json:"message"`
	PhoneNumber string    `json:"phone_number"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type RequestEmailVerificationResponse struct {
	Message   string    `json:"message"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
}

type AuthResponse struct {
	AccessToken           string            `json:"access_token"`
	AccessTokenExpiresAt  time.Time         `json:"access_token_expires_at"`
	RefreshToken          string            `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time         `json:"refresh_token_expires_at"`
	User                  AuthenticatedUser `json:"user"`
}

type AuthenticatedUser struct {
	ID            string  `json:"id"`
	Username      string  `json:"username"`
	Phone         string  `json:"phone"`
	PhoneVerified bool    `json:"phone_verified"`
	Email         *string `json:"email,omitempty"`
	EmailVerified bool    `json:"email_verified"`
	Status        string  `json:"status"`
}

type AuthenticatedTipster struct {
	DisplayName  string  `json:"display_name"`
	Bio          *string `json:"bio,omitempty"`
	CategorySlug *string `json:"category_slug,omitempty"`
	Verified     bool    `json:"verified"`
	Status       string  `json:"status"`
}

type AuthMeResponse struct {
	Authenticated            bool                  `json:"authenticated"`
	SessionID                string                `json:"session_id"`
	AccessTokenIssuedAt      time.Time             `json:"access_token_issued_at"`
	AccessTokenExpiresAt     time.Time             `json:"access_token_expires_at"`
	User                     AuthenticatedUser     `json:"user"`
	IsTipster                bool                  `json:"is_tipster"`
	CanAccessTipsterFeatures bool                  `json:"can_access_tipster_features"`
	Tipster                  *AuthenticatedTipster `json:"tipster,omitempty"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type VerifyEmailResponse struct {
	Message       string `json:"message"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

type RequestOTPEnvelope struct {
	Error   bool               `json:"error"`
	Message string             `json:"message"`
	Data    RequestOTPResponse `json:"data"`
}

type RequestEmailVerificationEnvelope struct {
	Error   bool                             `json:"error"`
	Message string                           `json:"message"`
	Data    RequestEmailVerificationResponse `json:"data"`
}

type AuthResponseEnvelope struct {
	Error   bool         `json:"error"`
	Message string       `json:"message"`
	Data    AuthResponse `json:"data"`
}

type AuthenticatedUserEnvelope struct {
	Error   bool              `json:"error"`
	Message string            `json:"message"`
	Data    AuthenticatedUser `json:"data"`
}

type AuthMeEnvelope struct {
	Error   bool           `json:"error"`
	Message string         `json:"message"`
	Data    AuthMeResponse `json:"data"`
}

type MessageEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    MessageResponse `json:"data"`
}

type VerifyEmailEnvelope struct {
	Error   bool                `json:"error"`
	Message string              `json:"message"`
	Data    VerifyEmailResponse `json:"data"`
}
