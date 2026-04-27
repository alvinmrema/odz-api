package tipsters

type ProfileResponse struct {
	UserID        string              `json:"user_id"`
	DisplayName   string              `json:"display_name"`
	Bio           *string             `json:"bio,omitempty"`
	CategorySlug  *string             `json:"category_slug,omitempty"`
	Verified      bool                `json:"verified"`
	Status        string              `json:"status"`
	EmailVerified bool                `json:"email_verified"`
	Performance   PerformanceResponse `json:"performance"`
}

type PerformanceResponse struct {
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

type ProfileEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    ProfileResponse `json:"data"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type MessageEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    MessageResponse `json:"data"`
}

type PublicProfileResponse struct {
	UserID       string              `json:"user_id"`
	DisplayName  string              `json:"display_name"`
	Bio          *string             `json:"bio,omitempty"`
	CategorySlug *string             `json:"category_slug,omitempty"`
	Verified     bool                `json:"verified"`
	Performance  PerformanceResponse `json:"performance"`
}

type PublicProfileEnvelope struct {
	Error   bool                  `json:"error"`
	Message string                `json:"message"`
	Data    PublicProfileResponse `json:"data"`
}

type PublicProfileListResponse struct {
	Tipsters   []PublicProfileResponse `json:"tipsters"`
	Pagination Pagination              `json:"pagination"`
}

type PublicProfileListEnvelope struct {
	Error   bool                      `json:"error"`
	Message string                    `json:"message"`
	Data    PublicProfileListResponse `json:"data"`
}

type EarningSummaryResponse struct {
	TipsterUserID        string  `json:"tipster_user_id"`
	Currency             string  `json:"currency"`
	TotalGross           float64 `json:"total_gross"`
	PlatformFees         float64 `json:"platform_fees"`
	TotalEarned          float64 `json:"total_earned"`
	AvailableBalance     float64 `json:"available_balance"`
	PendingPayoutAmount  float64 `json:"pending_payout_amount"`
	PaidAmount           float64 `json:"paid_amount"`
	ReversedAmount       float64 `json:"reversed_amount"`
	AvailableEntries     int     `json:"available_entries"`
	PendingPayoutEntries int     `json:"pending_payout_entries"`
	PaidEntries          int     `json:"paid_entries"`
	ReversedEntries      int     `json:"reversed_entries"`
}

type EarningEntryResponse struct {
	ID                string  `json:"id"`
	TipsterUserID     string  `json:"tipster_user_id"`
	PurchaseID        string  `json:"purchase_id"`
	PurchaseRequestID *string `json:"purchase_request_id,omitempty"`
	BetslipID         string  `json:"betslip_id"`
	BetslipTitle      string  `json:"betslip_title"`
	BuyerUserID       string  `json:"buyer_user_id"`
	BuyerUsername     string  `json:"buyer_username"`
	GrossAmount       float64 `json:"gross_amount"`
	PlatformFeeAmount float64 `json:"platform_fee_amount"`
	TipsterAmount     float64 `json:"tipster_amount"`
	Currency          string  `json:"currency"`
	Status            string  `json:"status"`
	EarnedAt          string  `json:"earned_at"`
	CreatedAt         string  `json:"created_at"`
}

type EarningListResponse struct {
	Earnings   []EarningEntryResponse `json:"earnings"`
	Pagination Pagination             `json:"pagination"`
}

type PayoutResponse struct {
	ID            string  `json:"id"`
	TipsterUserID string  `json:"tipster_user_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"`
	EarningCount  int     `json:"earning_count"`
	PaidAt        *string `json:"paid_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type PayoutListResponse struct {
	Payouts    []PayoutResponse `json:"payouts"`
	Pagination Pagination       `json:"pagination"`
}

type EarningSummaryEnvelope struct {
	Error   bool                   `json:"error"`
	Message string                 `json:"message"`
	Data    EarningSummaryResponse `json:"data"`
}

type EarningListEnvelope struct {
	Error   bool                `json:"error"`
	Message string              `json:"message"`
	Data    EarningListResponse `json:"data"`
}

type PayoutListEnvelope struct {
	Error   bool               `json:"error"`
	Message string             `json:"message"`
	Data    PayoutListResponse `json:"data"`
}

type Pagination struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}
