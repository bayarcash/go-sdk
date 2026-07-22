package bayarcash

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

const testSecret = "sk_test_secret"

// expectedChecksum reimplements the documented gateway recipe independently of
// the SDK: ksort by key, join values with "|", HMAC-SHA256 with the secret.
func expectedChecksum(secret string, fields map[string]string) string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fields[k]
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestPaymentIntentChecksumMatchesServerRecipe(t *testing.T) {
	c := New("test-token")
	req := PaymentIntentRequest{
		PaymentChannel: []int{5},
		OrderNumber:    "ORD1",
		Amount:         "10.00",
		PayerName:      "John Doe",
		PayerEmail:     "john@example.com",
	}
	want := expectedChecksum(testSecret, map[string]string{
		"payment_channel": "5",
		"order_number":    "ORD1",
		"amount":          "10.00",
		"payer_name":      "John Doe",
		"payer_email":     "john@example.com",
	})
	if got := c.CreatePaymentIntentChecksumValue(testSecret, req); got != want {
		t.Fatalf("checksum mismatch:\n got %s\nwant %s", got, want)
	}
	// Lowercase hex, 64 chars.
	got := c.CreatePaymentIntentChecksumValue(testSecret, req)
	if len(got) != 64 || got != strings.ToLower(got) {
		t.Fatalf("expected 64-char lowercase hex, got %q", got)
	}
}

func TestPaymentChannelNoneIsEmpty(t *testing.T) {
	c := New("test-token")
	base := PaymentIntentRequest{OrderNumber: "ORD1", Amount: "10.00", PayerName: "John", PayerEmail: "a@b.com"}
	want := expectedChecksum(testSecret, map[string]string{
		"payment_channel": "",
		"order_number":    "ORD1",
		"amount":          "10.00",
		"payer_name":      "John",
		"payer_email":     "a@b.com",
	})
	if got := c.CreatePaymentIntentChecksumValue(testSecret, base); got != want {
		t.Fatalf("empty channel checksum mismatch:\n got %s\nwant %s", got, want)
	}
}

func TestMultiplePaymentChannelsAreCommaJoined(t *testing.T) {
	c := New("test-token")
	req := PaymentIntentRequest{
		PaymentChannel: []int{1, 2},
		OrderNumber:    "ORD1",
		Amount:         "10.00",
		PayerName:      "John",
		PayerEmail:     "a@b.com",
	}
	want := expectedChecksum(testSecret, map[string]string{
		"payment_channel": "1,2",
		"order_number":    "ORD1",
		"amount":          "10.00",
		"payer_name":      "John",
		"payer_email":     "a@b.com",
	})
	if got := c.CreatePaymentIntentChecksumValue(testSecret, req); got != want {
		t.Fatalf("multi-channel checksum mismatch:\n got %s\nwant %s", got, want)
	}
}

func TestMisspelledAliasMatchesCorrectMethod(t *testing.T) {
	c := New("test-token")
	req := PaymentIntentRequest{PaymentChannel: []int{5}, OrderNumber: "ORD1", Amount: "10.00", PayerName: "John", PayerEmail: "a@b.com"}
	if c.CreatePaymentIntenChecksumValue(testSecret, req) != c.CreatePaymentIntentChecksumValue(testSecret, req) {
		t.Fatal("misspelled alias does not match correct method")
	}
}

func TestDirectDebitEnrolmentChecksumMatchesServerRecipe(t *testing.T) {
	c := New("test-token")
	req := DirectDebitEnrolmentRequest{
		OrderNumber:          "ORD1",
		Amount:               "10.00",
		PayerName:            "John Doe",
		PayerEmail:           "john@example.com",
		PayerTelephoneNumber: "0123456789",
		PayerIDType:          1,
		PayerID:              "900101011234",
		ApplicationReason:    "Monthly subscription",
		FrequencyMode:        "MT",
	}
	want := expectedChecksum(testSecret, map[string]string{
		"order_number":           "ORD1",
		"amount":                 "10.00",
		"payer_name":             "John Doe",
		"payer_email":            "john@example.com",
		"payer_telephone_number": "0123456789",
		"payer_id_type":          "1",
		"payer_id":               "900101011234",
		"application_reason":     "Monthly subscription",
		"frequency_mode":         "MT",
	})
	if got := c.CreateFpxDirectDebitEnrolmentChecksumValue(testSecret, req); got != want {
		t.Fatalf("enrolment checksum mismatch:\n got %s\nwant %s", got, want)
	}
}

func TestDirectDebitMaintenanceChecksumMatchesServerRecipe(t *testing.T) {
	c := New("test-token")
	req := DirectDebitMaintenanceRequest{
		Amount:               "10.00",
		PayerEmail:           "john@example.com",
		PayerTelephoneNumber: "0123456789",
		ApplicationReason:    "Update amount",
		FrequencyMode:        "MT",
	}
	want := expectedChecksum(testSecret, map[string]string{
		"amount":                 "10.00",
		"payer_email":            "john@example.com",
		"payer_telephone_number": "0123456789",
		"application_reason":     "Update amount",
		"frequency_mode":         "MT",
	})
	if got := c.CreateFpxDirectDebitMaintenanceChecksumValue(testSecret, req); got != want {
		t.Fatalf("maintenance checksum mismatch:\n got %s\nwant %s", got, want)
	}
}

func TestChecksumFallsBackToConfiguredSecret(t *testing.T) {
	c := New("test-token", WithSecretKey(testSecret))
	req := PaymentIntentRequest{PaymentChannel: []int{5}, OrderNumber: "ORD1", Amount: "10.00", PayerName: "John Doe", PayerEmail: "john@example.com"}
	withEmpty := c.CreatePaymentIntentChecksumValue("", req)
	withExplicit := c.CreatePaymentIntentChecksumValue(testSecret, req)
	if withEmpty != withExplicit {
		t.Fatal("empty per-call secret should fall back to the configured secret key")
	}
}
