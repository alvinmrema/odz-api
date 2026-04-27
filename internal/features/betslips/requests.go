package betslips

type CreateBetslipRequest struct {
	BookmakerID string    `json:"bookmaker_id" validate:"required,uuid"`
	Title       string    `json:"title" validate:"required,min=3,max=150"`
	Description *string   `json:"description,omitempty" validate:"omitempty,max=2000"`
	TotalOdds   float64   `json:"total_odds" validate:"required,gt=0"`
	StakePrice  float64   `json:"stake_price" validate:"gte=0"`
	RiskLevel   RiskLevel `json:"risk_level" validate:"required,oneof=low medium high"`
	Sport       string    `json:"sport" validate:"required,max=50"`
	ExpiresAt   string    `json:"expires_at" validate:"required"`
}

type UpdateBetslipRequest struct {
	BookmakerID *string    `json:"bookmaker_id,omitempty" validate:"omitempty,uuid"`
	Title       *string    `json:"title,omitempty" validate:"omitempty,min=3,max=150"`
	Description *string    `json:"description,omitempty" validate:"omitempty,max=2000"`
	TotalOdds   *float64   `json:"total_odds,omitempty" validate:"omitempty,gt=0"`
	StakePrice  *float64   `json:"stake_price,omitempty" validate:"omitempty,gte=0"`
	RiskLevel   *RiskLevel `json:"risk_level,omitempty" validate:"omitempty,oneof=low medium high"`
	Sport       *string    `json:"sport,omitempty" validate:"omitempty,max=50"`
	ExpiresAt   *string    `json:"expires_at,omitempty"`
}

type CreateLegRequest struct {
	Position      int     `json:"position" validate:"required,gt=0"`
	EventName     string  `json:"event_name" validate:"required,max=255"`
	MarketType    string  `json:"market_type" validate:"required,max=100"`
	Selection     string  `json:"selection" validate:"required,max=255"`
	Odds          float64 `json:"odds" validate:"required,gt=0"`
	EventStartsAt *string `json:"event_starts_at,omitempty"`
}

type UpdateLegRequest struct {
	Position      *int     `json:"position,omitempty" validate:"omitempty,gt=0"`
	EventName     *string  `json:"event_name,omitempty" validate:"omitempty,max=255"`
	MarketType    *string  `json:"market_type,omitempty" validate:"omitempty,max=100"`
	Selection     *string  `json:"selection,omitempty" validate:"omitempty,max=255"`
	Odds          *float64 `json:"odds,omitempty" validate:"omitempty,gt=0"`
	EventStartsAt *string  `json:"event_starts_at,omitempty"`
}

type DiscoveryQuery struct {
	Q             string `json:"q"`
	BookmakerID   string `json:"bookmaker_id"`
	TipsterUserID string `json:"tipster_user_id"`
	Sport         string `json:"sport"`
	RiskLevel     string `json:"risk_level"`
	Limit         int    `json:"limit"`
	Offset        int    `json:"offset"`
}
