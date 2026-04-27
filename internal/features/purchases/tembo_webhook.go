package purchases

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
)

type TemboWebhookEnvelope struct {
	Timestamp string          `json:"timestamp"`
	Signature string          `json:"signature"`
	Payload   json.RawMessage `json:"payload"`
}

type TemboWebhookPayload struct {
	Event       string `json:"event"`
	Reference   string `json:"reference"`
	PaymentRef  string `json:"paymentReference"`
	Status      string `json:"status"`
	Message     string `json:"message"`
	Transaction struct {
		ID               string `json:"id"`
		Reference        string `json:"reference"`
		PaymentReference string `json:"paymentReference"`
		Status           string `json:"status"`
	} `json:"transaction"`
}

func validateTemboWebhookSignature(key string, envelope TemboWebhookEnvelope) bool {
	if strings.TrimSpace(key) == "" {
		return true
	}

	payloadString := string(envelope.Payload)
	message := envelope.Timestamp + "." + payloadString

	decodedKey, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		decodedKey = []byte(key)
	}

	mac := hmac.New(sha256.New, decodedKey)
	_, _ = mac.Write([]byte(message))
	expectedHex := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(strings.ToLower(strings.TrimSpace(envelope.Signature))), []byte(expectedHex))
}

func providerReferenceFromTemboPayload(payload TemboWebhookPayload) string {
	switch {
	case strings.TrimSpace(payload.Transaction.Reference) != "":
		return strings.TrimSpace(payload.Transaction.Reference)
	case strings.TrimSpace(payload.Reference) != "":
		return strings.TrimSpace(payload.Reference)
	case strings.TrimSpace(payload.Transaction.PaymentReference) != "":
		return strings.TrimSpace(payload.Transaction.PaymentReference)
	default:
		return strings.TrimSpace(payload.PaymentRef)
	}
}

func providerTransactionIDFromTemboPayload(payload TemboWebhookPayload) string {
	return strings.TrimSpace(payload.Transaction.ID)
}
