package purchases

type PurchaseRequestResponse struct {
	ID                    string  `json:"id"`
	UserID                string  `json:"user_id"`
	BetslipID             string  `json:"betslip_id"`
	PhoneNumber           string  `json:"phone_number"`
	MNO                   string  `json:"mno"`
	Amount                float64 `json:"amount"`
	Currency              string  `json:"currency"`
	Status                string  `json:"status"`
	Provider              string  `json:"provider"`
	ProviderReference     string  `json:"provider_reference"`
	ProviderTransactionID *string `json:"provider_transaction_id,omitempty"`
	FailureReason         *string `json:"failure_reason,omitempty"`
	RequestedAt           string  `json:"requested_at"`
	ConfirmedAt           *string `json:"confirmed_at,omitempty"`
	FailedAt              *string `json:"failed_at,omitempty"`
	ExpiresAt             string  `json:"expires_at"`
	CreatedAt             string  `json:"created_at"`
	UpdatedAt             string  `json:"updated_at"`
}

type Pagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type PurchaseRequestListResponse struct {
	PurchaseRequests []PurchaseRequestResponse `json:"purchase_requests"`
	Pagination       Pagination                `json:"pagination"`
}

type PurchaseRequestEnvelope struct {
	Error   bool                    `json:"error"`
	Message string                  `json:"message"`
	Data    PurchaseRequestResponse `json:"data"`
}

type PurchaseRequestListEnvelope struct {
	Error   bool                        `json:"error"`
	Message string                      `json:"message"`
	Data    PurchaseRequestListResponse `json:"data"`
}

type PurchasedBetslipResponse struct {
	ID                 string                 `json:"id"`
	Title              string                 `json:"title"`
	Description        *string                `json:"description,omitempty"`
	TotalOdds          float64                `json:"total_odds"`
	StakePrice         float64                `json:"stake_price"`
	RiskLevel          string                 `json:"risk_level"`
	Sport              string                 `json:"sport"`
	ExpiresAt          string                 `json:"expires_at"`
	PublishedAt        *string                `json:"published_at,omitempty"`
	IsExpired          bool                   `json:"is_expired"`
	TipsterUserID      string                 `json:"tipster_user_id"`
	TipsterDisplayName string                 `json:"tipster_display_name"`
	BookmakerID        string                 `json:"bookmaker_id"`
	BookmakerName      string                 `json:"bookmaker_name"`
	BookmakerCode      string                 `json:"bookmaker_code"`
	Legs               []PurchasedLegResponse `json:"legs,omitempty"`
}

type PurchasedLegResponse struct {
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

type PurchaseResponse struct {
	ID                string                   `json:"id"`
	UserID            string                   `json:"user_id"`
	BetslipID         string                   `json:"betslip_id"`
	PurchaseRequestID *string                  `json:"purchase_request_id,omitempty"`
	Amount            float64                  `json:"amount"`
	PurchasedAt       string                   `json:"purchased_at"`
	CreatedAt         string                   `json:"created_at"`
	Betslip           PurchasedBetslipResponse `json:"betslip"`
}

type PurchaseListResponse struct {
	Purchases  []PurchaseResponse `json:"purchases"`
	Pagination Pagination         `json:"pagination"`
}

type PurchaseEnvelope struct {
	Error   bool             `json:"error"`
	Message string           `json:"message"`
	Data    PurchaseResponse `json:"data"`
}

type PurchaseListEnvelope struct {
	Error   bool                 `json:"error"`
	Message string               `json:"message"`
	Data    PurchaseListResponse `json:"data"`
}

type PurchasedBetslipListResponse struct {
	Betslips   []PurchasedBetslipResponse `json:"betslips"`
	Pagination Pagination                 `json:"pagination"`
}

type PurchasedBetslipEnvelope struct {
	Error   bool                     `json:"error"`
	Message string                   `json:"message"`
	Data    PurchasedBetslipResponse `json:"data"`
}

type PurchasedBetslipListEnvelope struct {
	Error   bool                         `json:"error"`
	Message string                       `json:"message"`
	Data    PurchasedBetslipListResponse `json:"data"`
}
