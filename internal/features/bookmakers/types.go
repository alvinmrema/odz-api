package bookmakers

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

type ListFilter struct {
	Query  *string
	Limit  int
	Offset int
}
