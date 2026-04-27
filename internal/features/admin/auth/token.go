package adminauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type AccessTokenClaims struct {
	AdminID   uuid.UUID
	SessionID uuid.UUID
	ExpiresAt time.Time
	IssuedAt  time.Time
}

type tokenHeader struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
}

type tokenClaims struct {
	Subject   string `json:"sub"`
	SessionID string `json:"sid"`
	ExpiresAt int64  `json:"exp"`
	IssuedAt  int64  `json:"iat"`
}

func generateAccessToken(secret string, ttl time.Duration, adminID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
	headerPayload := tokenHeader{
		Algorithm: "HS256",
		Type:      "JWT",
	}

	expiresAt := now.UTC().Add(ttl)
	claimsPayload := tokenClaims{
		Subject:   adminID.String(),
		SessionID: sessionID.String(),
		ExpiresAt: expiresAt.Unix(),
		IssuedAt:  now.UTC().Unix(),
	}

	headerJSON, err := json.Marshal(headerPayload)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("marshal admin access token header: %w", err)
	}

	claimsJSON, err := json.Marshal(claimsPayload)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("marshal admin access token claims: %w", err)
	}

	unsignedToken := encodeTokenSegment(headerJSON) + "." + encodeTokenSegment(claimsJSON)
	signature := signToken(secret, unsignedToken)

	return unsignedToken + "." + signature, expiresAt, nil
}

func parseAccessToken(secret, token string, now time.Time) (*AccessTokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidAccessToken
	}

	unsignedToken := parts[0] + "." + parts[1]
	expectedSignature := signToken(secret, unsignedToken)
	if !hmac.Equal([]byte(expectedSignature), []byte(parts[2])) {
		return nil, ErrInvalidAccessToken
	}

	headerJSON, err := decodeTokenSegment(parts[0])
	if err != nil {
		return nil, ErrInvalidAccessToken
	}

	var header tokenHeader
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return nil, ErrInvalidAccessToken
	}
	if header.Algorithm != "HS256" || header.Type != "JWT" {
		return nil, ErrInvalidAccessToken
	}

	claimsJSON, err := decodeTokenSegment(parts[1])
	if err != nil {
		return nil, ErrInvalidAccessToken
	}

	var claims tokenClaims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, ErrInvalidAccessToken
	}

	adminID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, ErrInvalidAccessToken
	}

	sessionID, err := uuid.Parse(claims.SessionID)
	if err != nil {
		return nil, ErrInvalidAccessToken
	}

	expiresAt := time.Unix(claims.ExpiresAt, 0).UTC()
	if !now.UTC().Before(expiresAt) {
		return nil, ErrInvalidAccessToken
	}

	issuedAt := time.Unix(claims.IssuedAt, 0).UTC()
	if issuedAt.IsZero() {
		return nil, errors.New("invalid admin access token issue time")
	}

	return &AccessTokenClaims{
		AdminID:   adminID,
		SessionID: sessionID,
		ExpiresAt: expiresAt,
		IssuedAt:  issuedAt,
	}, nil
}

func encodeTokenSegment(payload []byte) string {
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodeTokenSegment(segment string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(segment)
}

func signToken(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
