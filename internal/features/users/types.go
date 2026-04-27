package users

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
)

type User struct {
	ID            uuid.UUID  `json:"id"`
	Username      string     `json:"username"`
	Phone         string     `json:"phone"`
	PhoneVerified bool       `json:"phone_verified"`
	Email         *string    `json:"email,omitempty"`
	EmailVerified bool       `json:"email_verified"`
	Status        Status     `json:"status"`
	AvatarURL     *string    `json:"avatar_url,omitempty"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type ProfileUpdate struct {
	UserID    uuid.UUID
	Username  *string
	Email     *string
	AvatarURL *string
	UpdatedAt time.Time
}
