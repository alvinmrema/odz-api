package purchases

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

type TemboProvider struct {
	logger     *zap.SugaredLogger
	baseURL    string
	accountID  string
	secretKey  string
	httpClient *http.Client
	now        func() time.Time
}

func NewTemboProvider(logger *zap.SugaredLogger, baseURL, accountID, secretKey string, timeout time.Duration) *TemboProvider {
	return &TemboProvider{
		logger:    logger,
		baseURL:   strings.TrimRight(baseURL, "/"),
		accountID: accountID,
		secretKey: secretKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		now: time.Now,
	}
}

func (p *TemboProvider) InitiateCollection(ctx context.Context, request CollectionInitiation) (CollectionInitiationResult, error) {
	if p.baseURL == "" || p.accountID == "" || p.secretKey == "" {
		transactionID := fmt.Sprintf("mock-%d", p.now().UTC().UnixNano())
		p.logger.Infow("simulating TemboPlus collection initiation",
			"provider_reference", request.ProviderReference,
			"phone_number", request.PhoneNumber,
			"mno", request.MNO,
			"amount", request.Amount,
			"currency", request.Currency,
		)
		return CollectionInitiationResult{
			ProviderTransactionID: transactionID,
			Status:                StatusPendingCustomer,
		}, nil
	}

	payload := map[string]any{
		"transactionRef": request.ProviderReference,
		"phoneNumber":    request.PhoneNumber,
		"serviceCode":    string(request.MNO),
		"amount":         request.Amount,
		"currency":       request.Currency,
		"callbackUrl":    request.CallbackURL,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return CollectionInitiationResult{}, err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/collection", strings.NewReader(string(body)))
	if err != nil {
		return CollectionInitiationResult{}, err
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("x-account-id", p.accountID)
	httpRequest.Header.Set("x-secret-key", p.secretKey)
	httpRequest.Header.Set("x-request-id", request.PurchaseRequestID.String())

	response, err := p.httpClient.Do(httpRequest)
	if err != nil {
		return CollectionInitiationResult{}, err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return CollectionInitiationResult{}, fmt.Errorf("tembo initiation failed with status %d", response.StatusCode)
	}

	var result struct {
		TransactionID string `json:"transactionId"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return CollectionInitiationResult{}, err
	}
	if strings.TrimSpace(result.TransactionID) == "" {
		return CollectionInitiationResult{}, fmt.Errorf("tembo initiation response missing transactionId")
	}

	return CollectionInitiationResult{
		ProviderTransactionID: result.TransactionID,
		Status:                StatusPendingCustomer,
	}, nil
}

func (p *TemboProvider) GetCollectionStatus(ctx context.Context, request CollectionStatusRequest) (CollectionStatusResult, error) {
	if p.baseURL == "" || p.accountID == "" || p.secretKey == "" {
		p.logger.Infow("simulating TemboPlus collection status lookup",
			"provider_reference", request.ProviderReference,
			"provider_transaction_id", stringValue(request.ProviderTransactionID),
		)
		return CollectionStatusResult{
			ProviderTransactionID: stringValue(request.ProviderTransactionID),
			Status:                StatusPendingCustomer,
		}, nil
	}

	payload := map[string]any{
		"transactionRef": request.ProviderReference,
	}
	if transactionID := stringValue(request.ProviderTransactionID); transactionID != "" {
		payload["transactionId"] = transactionID
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return CollectionStatusResult{}, err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/collection/status", strings.NewReader(string(body)))
	if err != nil {
		return CollectionStatusResult{}, err
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("x-account-id", p.accountID)
	httpRequest.Header.Set("x-secret-key", p.secretKey)
	httpRequest.Header.Set("x-request-id", request.PurchaseRequestID.String())

	response, err := p.httpClient.Do(httpRequest)
	if err != nil {
		return CollectionStatusResult{}, err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return CollectionStatusResult{}, fmt.Errorf("tembo status lookup failed with status %d", response.StatusCode)
	}

	var result struct {
		TransactionID string `json:"transactionId"`
		Status        string `json:"status"`
		Message       string `json:"message"`
		Transaction   struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Message string `json:"message"`
		} `json:"transaction"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return CollectionStatusResult{}, err
	}

	transactionID := strings.TrimSpace(result.TransactionID)
	if transactionID == "" {
		transactionID = strings.TrimSpace(result.Transaction.ID)
	}
	if transactionID == "" {
		transactionID = stringValue(request.ProviderTransactionID)
	}

	message := strings.TrimSpace(result.Message)
	if message == "" {
		message = strings.TrimSpace(result.Transaction.Message)
	}

	status := strings.TrimSpace(result.Status)
	if status == "" {
		status = strings.TrimSpace(result.Transaction.Status)
	}

	return CollectionStatusResult{
		ProviderTransactionID: transactionID,
		Status:                temboStatusToPurchaseStatus(status),
		FailureReason:         message,
	}, nil
}

func temboStatusToPurchaseStatus(status string) Status {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "success", "successful", "completed", "paid":
		return StatusConfirmed
	case "failed", "rejected":
		return StatusFailed
	case "expired":
		return StatusExpired
	case "cancelled", "canceled":
		return StatusCancelled
	case "created", "initiated", "queued":
		return StatusPendingProvider
	default:
		return StatusPendingCustomer
	}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}
