package betslips

type LegResponse struct {
	ID            string  `json:"id"`
	BetslipID     string  `json:"betslip_id"`
	Position      int     `json:"position"`
	EventName     string  `json:"event_name"`
	MarketType    string  `json:"market_type"`
	Selection     string  `json:"selection"`
	Odds          float64 `json:"odds"`
	EventStartsAt *string `json:"event_starts_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
}

type BetslipResponse struct {
	ID            string        `json:"id"`
	TipsterUserID string        `json:"tipster_user_id"`
	BookmakerID   string        `json:"bookmaker_id"`
	Title         string        `json:"title"`
	Description   *string       `json:"description,omitempty"`
	TotalOdds     float64       `json:"total_odds"`
	StakePrice    float64       `json:"stake_price"`
	RiskLevel     string        `json:"risk_level"`
	Sport         string        `json:"sport"`
	Status        string        `json:"status"`
	ExpiresAt     string        `json:"expires_at"`
	PublishedAt   *string       `json:"published_at,omitempty"`
	CreatedAt     string        `json:"created_at"`
	UpdatedAt     string        `json:"updated_at"`
	Legs          []LegResponse `json:"legs"`
}

type BetslipEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    BetslipResponse `json:"data"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type MessageEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    MessageResponse `json:"data"`
}

type DiscoveryTipsterResponse struct {
	UserID      string                     `json:"user_id"`
	DisplayName string                     `json:"display_name"`
	Performance TipsterPerformanceResponse `json:"performance"`
}

type TipsterPerformanceResponse struct {
	PublishedBetslips int      `json:"published_betslips"`
	SettledBetslips   int      `json:"settled_betslips"`
	WonBetslips       int      `json:"won_betslips"`
	LostBetslips      int      `json:"lost_betslips"`
	VoidBetslips      int      `json:"void_betslips"`
	BetslipWinRate    float64  `json:"betslip_win_rate"`
	AverageOdds       float64  `json:"average_odds"`
	RecentForm        []string `json:"recent_form"`
	SettledLegs       int      `json:"settled_legs"`
	WonLegs           int      `json:"won_legs"`
	LostLegs          int      `json:"lost_legs"`
	VoidLegs          int      `json:"void_legs"`
	LegWinRate        float64  `json:"leg_win_rate"`
}

type DiscoveryBookmakerResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type DiscoveryBetslipResponse struct {
	ID          string                     `json:"id"`
	Title       string                     `json:"title"`
	Description *string                    `json:"description,omitempty"`
	TotalOdds   float64                    `json:"total_odds"`
	StakePrice  float64                    `json:"stake_price"`
	RiskLevel   string                     `json:"risk_level"`
	Sport       string                     `json:"sport"`
	ExpiresAt   string                     `json:"expires_at"`
	PublishedAt *string                    `json:"published_at,omitempty"`
	CreatedAt   string                     `json:"created_at"`
	IsExpired   bool                       `json:"is_expired"`
	IsPurchased bool                       `json:"is_purchased"`
	IsLocked    bool                       `json:"is_locked"`
	Tipster     DiscoveryTipsterResponse   `json:"tipster"`
	Bookmaker   DiscoveryBookmakerResponse `json:"bookmaker"`
	Legs        []LegResponse              `json:"legs"`
}

type Pagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type DiscoveryListResponse struct {
	Betslips   []DiscoveryBetslipResponse `json:"betslips"`
	Pagination Pagination                 `json:"pagination"`
}

type DiscoveryListEnvelope struct {
	Error   bool                  `json:"error"`
	Message string                `json:"message"`
	Data    DiscoveryListResponse `json:"data"`
}

type DiscoveryEnvelope struct {
	Error   bool                     `json:"error"`
	Message string                   `json:"message"`
	Data    DiscoveryBetslipResponse `json:"data"`
}
