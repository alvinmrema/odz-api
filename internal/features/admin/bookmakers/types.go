package adminbookmakers

import (
	"time"

	"github.com/google/uuid"
)

type Bookmaker struct {
	ID         uuid.UUID
	Name       string
	Code       string
	WebsiteURL *string
	LogoURL    *string
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CreateBookmaker struct {
	ID         uuid.UUID
	Name       string
	Code       string
	WebsiteURL *string
	LogoURL    *string
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type BookmakerUpdate struct {
	ID            uuid.UUID
	Name          *string
	SetName       bool
	Code          *string
	SetCode       bool
	WebsiteURL    *string
	SetWebsiteURL bool
	LogoURL       *string
	SetLogoURL    bool
	IsActive      *bool
	SetIsActive   bool
	UpdatedAt     time.Time
}

type ListFilter struct {
	Query    *string
	IsActive *bool
	Limit    int
	Offset   int
}

type AuditLog struct {
	ID           uuid.UUID
	AdminID      *uuid.UUID
	Action       string
	ResourceType string
	ResourceID   *uuid.UUID
	Details      *string
	IPAddress    *string
	UserAgent    *string
	CreatedAt    time.Time
}
