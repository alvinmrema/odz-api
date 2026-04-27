package adminauth

import "time"

type LoginChallengeResponse struct {
	Message   string    `json:"message"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
}

type AuthResponse struct {
	AccessToken           string             `json:"access_token"`
	AccessTokenExpiresAt  time.Time          `json:"access_token_expires_at"`
	RefreshToken          string             `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time          `json:"refresh_token_expires_at"`
	Admin                 AuthenticatedAdmin `json:"admin"`
}

type AuthenticatedAdmin struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

type AdminMeResponse struct {
	Authenticated        bool               `json:"authenticated"`
	SessionID            string             `json:"session_id"`
	AccessTokenIssuedAt  time.Time          `json:"access_token_issued_at"`
	AccessTokenExpiresAt time.Time          `json:"access_token_expires_at"`
	Admin                AuthenticatedAdmin `json:"admin"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type LoginChallengeEnvelope struct {
	Error   bool                   `json:"error"`
	Message string                 `json:"message"`
	Data    LoginChallengeResponse `json:"data"`
}

type AuthResponseEnvelope struct {
	Error   bool         `json:"error"`
	Message string       `json:"message"`
	Data    AuthResponse `json:"data"`
}

type AdminMeEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    AdminMeResponse `json:"data"`
}

type MessageEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    MessageResponse `json:"data"`
}
