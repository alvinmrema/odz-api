package adminpayments

type PurchaseRequestResponse struct {
	ID                     string  `json:"id"`
	UserID                 string  `json:"user_id"`
	Username               string  `json:"username"`
	UserPhone              string  `json:"user_phone"`
	UserEmail              *string `json:"user_email,omitempty"`
	BetslipID              string  `json:"betslip_id"`
	BetslipTitle           string  `json:"betslip_title"`
	PhoneNumber            string  `json:"phone_number"`
	MNO                    string  `json:"mno"`
	Amount                 float64 `json:"amount"`
	Currency               string  `json:"currency"`
	Status                 string  `json:"status"`
	Provider               string  `json:"provider"`
	ProviderReference      string  `json:"provider_reference"`
	ProviderTransactionID  *string `json:"provider_transaction_id,omitempty"`
	FailureReason          *string `json:"failure_reason,omitempty"`
	RequestedAt            string  `json:"requested_at"`
	ConfirmedAt            *string `json:"confirmed_at,omitempty"`
	FailedAt               *string `json:"failed_at,omitempty"`
	ExpiresAt              string  `json:"expires_at"`
	LastReconciledAt       *string `json:"last_reconciled_at,omitempty"`
	ReconciliationAttempts int     `json:"reconciliation_attempts"`
	ReconciliationError    *string `json:"reconciliation_error,omitempty"`
	CreatedAt              string  `json:"created_at"`
	UpdatedAt              string  `json:"updated_at"`
}

type PurchaseResponse struct {
	ID                string  `json:"id"`
	UserID            string  `json:"user_id"`
	Username          string  `json:"username"`
	UserPhone         string  `json:"user_phone"`
	UserEmail         *string `json:"user_email,omitempty"`
	BetslipID         string  `json:"betslip_id"`
	BetslipTitle      string  `json:"betslip_title"`
	PurchaseRequestID *string `json:"purchase_request_id,omitempty"`
	Amount            float64 `json:"amount"`
	PurchasedAt       string  `json:"purchased_at"`
	CreatedAt         string  `json:"created_at"`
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

type PurchaseListResponse struct {
	Purchases  []PurchaseResponse `json:"purchases"`
	Pagination Pagination         `json:"pagination"`
}

type ReconciliationResponse struct {
	Checked   int                     `json:"checked"`
	Confirmed int                     `json:"confirmed"`
	Failed    int                     `json:"failed"`
	Pending   int                     `json:"pending"`
	Errored   int                     `json:"errored"`
	Request   PurchaseRequestResponse `json:"request"`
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

type ReconciliationEnvelope struct {
	Error   bool                   `json:"error"`
	Message string                 `json:"message"`
	Data    ReconciliationResponse `json:"data"`
}
