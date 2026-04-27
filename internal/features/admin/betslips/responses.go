package adminbetslips

type TipsterSummaryResponse struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
}

type BookmakerSummaryResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type LegResponse struct {
	ID               string  `json:"id"`
	BetslipID        string  `json:"betslip_id"`
	Position         int     `json:"position"`
	EventName        string  `json:"event_name"`
	MarketType       string  `json:"market_type"`
	Selection        string  `json:"selection"`
	Odds             float64 `json:"odds"`
	EventStartsAt    *string `json:"event_starts_at,omitempty"`
	ResultStatus     string  `json:"result_status"`
	SettledAt        *string `json:"settled_at,omitempty"`
	SettledByAdminID *string `json:"settled_by_admin_id,omitempty"`
	CreatedAt        string  `json:"created_at"`
}

type BetslipResponse struct {
	ID               string                   `json:"id"`
	TipsterUserID    string                   `json:"tipster_user_id"`
	BookmakerID      string                   `json:"bookmaker_id"`
	Title            string                   `json:"title"`
	Description      *string                  `json:"description,omitempty"`
	TotalOdds        float64                  `json:"total_odds"`
	StakePrice       float64                  `json:"stake_price"`
	RiskLevel        string                   `json:"risk_level"`
	Sport            string                   `json:"sport"`
	Status           string                   `json:"status"`
	ResultStatus     string                   `json:"result_status"`
	ExpiresAt        string                   `json:"expires_at"`
	PublishedAt      *string                  `json:"published_at,omitempty"`
	SettledAt        *string                  `json:"settled_at,omitempty"`
	SettledByAdminID *string                  `json:"settled_by_admin_id,omitempty"`
	CreatedAt        string                   `json:"created_at"`
	UpdatedAt        string                   `json:"updated_at"`
	Tipster          TipsterSummaryResponse   `json:"tipster"`
	Bookmaker        BookmakerSummaryResponse `json:"bookmaker"`
	Legs             []LegResponse            `json:"legs"`
}

type Pagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type BetslipListResponse struct {
	Betslips   []BetslipResponse `json:"betslips"`
	Pagination Pagination        `json:"pagination"`
}

type BetslipEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    BetslipResponse `json:"data"`
}

type BetslipListEnvelope struct {
	Error   bool                `json:"error"`
	Message string              `json:"message"`
	Data    BetslipListResponse `json:"data"`
}
