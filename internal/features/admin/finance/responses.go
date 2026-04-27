package adminfinance

type SummaryResponse struct {
	GrossSales          float64 `json:"gross_sales"`
	PlatformFees        float64 `json:"platform_fees"`
	TipsterEarnings     float64 `json:"tipster_earnings"`
	AvailableBalance    float64 `json:"available_balance"`
	PendingPayoutAmount float64 `json:"pending_payout_amount"`
	PaidPayoutAmount    float64 `json:"paid_payout_amount"`
	ReversedAmount      float64 `json:"reversed_amount"`
	PurchaseCount       int     `json:"purchase_count"`
	EarningEntryCount   int     `json:"earning_entry_count"`
	PendingPayoutCount  int     `json:"pending_payout_count"`
	PaidPayoutCount     int     `json:"paid_payout_count"`
}

type TopTipsterResponse struct {
	TipsterUserID       string  `json:"tipster_user_id"`
	DisplayName         string  `json:"display_name"`
	Username            string  `json:"username"`
	GrossSales          float64 `json:"gross_sales"`
	PlatformFees        float64 `json:"platform_fees"`
	TipsterEarnings     float64 `json:"tipster_earnings"`
	PurchaseCount       int     `json:"purchase_count"`
	SettledBetslips     int     `json:"settled_betslips"`
	WonBetslips         int     `json:"won_betslips"`
	LostBetslips        int     `json:"lost_betslips"`
	VoidBetslips        int     `json:"void_betslips"`
	BetslipWinRate      float64 `json:"betslip_win_rate"`
	AvailableBalance    float64 `json:"available_balance"`
	PendingPayoutAmount float64 `json:"pending_payout_amount"`
	PaidAmount          float64 `json:"paid_amount"`
}

type TopTipstersResponse struct {
	Tipsters []TopTipsterResponse `json:"tipsters"`
	Limit    int                  `json:"limit"`
}

type SummaryEnvelope struct {
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Data    SummaryResponse `json:"data"`
}

type TopTipstersEnvelope struct {
	Error   bool                `json:"error"`
	Message string              `json:"message"`
	Data    TopTipstersResponse `json:"data"`
}
