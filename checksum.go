package bayarcash

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
)

// computeChecksum is the generic checksum primitive, byte-compatible with the
// gateway: sort the payload by key ascending, join the values with "|", then
// HMAC-SHA256 with the secret key and return the lowercase hex digest.
func computeChecksum(secretKey string, payload map[string]string) string {
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = payload[k]
	}
	payloadString := strings.Join(parts, "|")

	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(payloadString))
	return hex.EncodeToString(mac.Sum(nil))
}

// CreateChecksumValue computes the generic checksum over payload: the values are
// sorted by their keys, joined with "|", and signed with HMAC-SHA256. When
// secretKey is empty the client's configured secret key is used.
func (c *Client) CreateChecksumValue(secretKey string, payload map[string]string) string {
	return computeChecksum(c.resolveSecret(secretKey), payload)
}

// joinChannels renders a payment channel list the way the gateway signs it:
// comma-joined ids, or an empty string when there are none.
func joinChannels(channels []int) string {
	if len(channels) == 0 {
		return ""
	}
	parts := make([]string, len(channels))
	for i, ch := range channels {
		parts[i] = strconv.Itoa(ch)
	}
	return strings.Join(parts, ",")
}

// CreatePaymentIntentChecksumValue signs a payment intent. It signs
// payment_channel (comma-joined, empty if none), order_number, amount,
// payer_name, and payer_email. When secretKey is empty the client's configured
// secret key is used.
func (c *Client) CreatePaymentIntentChecksumValue(secretKey string, req PaymentIntentRequest) string {
	payload := map[string]string{
		"payment_channel": joinChannels(req.PaymentChannel),
		"order_number":    req.OrderNumber,
		"amount":          req.Amount,
		"payer_name":      req.PayerName,
		"payer_email":     req.PayerEmail,
	}
	return c.CreateChecksumValue(secretKey, payload)
}

// CreatePaymentIntenChecksumValue is a misspelled alias kept for parity with the
// PHP SDK.
//
// Deprecated: use CreatePaymentIntentChecksumValue.
func (c *Client) CreatePaymentIntenChecksumValue(secretKey string, req PaymentIntentRequest) string {
	return c.CreatePaymentIntentChecksumValue(secretKey, req)
}

// CreateFpxDirectDebitEnrolmentChecksumValue signs an FPX Direct Debit enrolment
// request. When secretKey is empty the client's configured secret key is used.
func (c *Client) CreateFpxDirectDebitEnrolmentChecksumValue(secretKey string, req DirectDebitEnrolmentRequest) string {
	payload := map[string]string{
		"order_number":           req.OrderNumber,
		"amount":                 req.Amount,
		"payer_name":             req.PayerName,
		"payer_email":            req.PayerEmail,
		"payer_telephone_number": req.PayerTelephoneNumber,
		"payer_id_type":          strconv.Itoa(req.PayerIDType),
		"payer_id":               req.PayerID,
		"application_reason":     req.ApplicationReason,
		"frequency_mode":         req.FrequencyMode,
	}
	return c.CreateChecksumValue(secretKey, payload)
}

// CreateFpxDirectDebitMaintenanceChecksumValue signs an FPX Direct Debit
// maintenance request. When secretKey is empty the client's configured secret
// key is used.
func (c *Client) CreateFpxDirectDebitMaintenanceChecksumValue(secretKey string, req DirectDebitMaintenanceRequest) string {
	payload := map[string]string{
		"amount":                 req.Amount,
		"payer_email":            req.PayerEmail,
		"payer_telephone_number": req.PayerTelephoneNumber,
		"application_reason":     req.ApplicationReason,
		"frequency_mode":         req.FrequencyMode,
	}
	return c.CreateChecksumValue(secretKey, payload)
}
