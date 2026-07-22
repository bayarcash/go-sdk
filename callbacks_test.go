package bayarcash

import "testing"

// sign produces a checksum over exactly the given fields, using the same generic
// primitive (ksort + "|" + HMAC) the gateway uses.
func sign(c *Client, fields map[string]string) string {
	return c.CreateChecksumValue(testSecret, fields)
}

// withChecksum copies fields into a CallbackData and appends a valid checksum.
func withChecksum(c *Client, fields map[string]string) CallbackData {
	cb := CallbackData{}
	for k, v := range fields {
		cb[k] = v
	}
	cb["checksum"] = sign(c, fields)
	return cb
}

func TestPreTransactionCallbackRoundTrip(t *testing.T) {
	c := New("test-token")
	fields := map[string]string{
		"record_type":               "pre_transaction",
		"exchange_reference_number": "REF1",
		"order_number":              "ORD1",
	}
	cb := withChecksum(c, fields)
	if !c.VerifyPreTransactionCallbackData(cb, testSecret) {
		t.Fatal("expected valid pre-transaction callback to verify")
	}
	cb["order_number"] = "TAMPERED"
	if c.VerifyPreTransactionCallbackData(cb, testSecret) {
		t.Fatal("tampered pre-transaction callback must not verify")
	}
}

func TestTransactionCallbackRoundTrip(t *testing.T) {
	c := New("test-token")
	fields := map[string]string{
		"record_type":               "transaction",
		"transaction_id":            "trx_1",
		"exchange_reference_number": "REF1",
		"exchange_transaction_id":   "EX1",
		"order_number":              "ORD1",
		"currency":                  "MYR",
		"amount":                    "10.00",
		"payer_name":                "John Doe",
		"payer_email":               "john@example.com",
		"payer_bank_name":           "Test Bank",
		"status":                    "3",
		"status_description":        "Approved",
		"datetime":                  "2026-01-01 12:00:00",
	}
	cb := withChecksum(c, fields)
	if !c.VerifyTransactionCallbackData(cb, testSecret) {
		t.Fatal("expected valid transaction callback to verify")
	}
	cb["amount"] = "99.00"
	if c.VerifyTransactionCallbackData(cb, testSecret) {
		t.Fatal("tampered transaction callback must not verify")
	}
}

func TestReturnURLCallbackRoundTrip(t *testing.T) {
	c := New("test-token")
	fields := map[string]string{
		"transaction_id":            "trx_1",
		"exchange_reference_number": "REF1",
		"exchange_transaction_id":   "EX1",
		"order_number":              "ORD1",
		"currency":                  "MYR",
		"amount":                    "10.00",
		"payer_bank_name":           "Test Bank",
		"status":                    "3",
		"status_description":        "Approved",
	}
	cb := withChecksum(c, fields)
	if !c.VerifyReturnUrlCallbackData(cb, testSecret) {
		t.Fatal("expected valid return-url callback to verify")
	}
	cb["status"] = "2"
	if c.VerifyReturnUrlCallbackData(cb, testSecret) {
		t.Fatal("tampered return-url callback must not verify")
	}
}

func TestDirectDebitBankApprovalCallbackRoundTrip(t *testing.T) {
	c := New("test-token")
	fields := map[string]string{
		"record_type":              "bank_approval",
		"approval_date":            "2026-01-01",
		"approval_status":          "approved",
		"mandate_id":               "mdt_1",
		"mandate_reference_number": "MREF1",
		"order_number":             "ORD1",
		"payer_bank_code_hashed":   "hashed",
		"payer_bank_code":          "ABB0233",
		"payer_bank_account_no":    "****1234",
		"application_type":         "01",
	}
	cb := withChecksum(c, fields)
	if !c.VerifyDirectDebitBankApprovalCallbackData(cb, testSecret) {
		t.Fatal("expected valid bank-approval callback to verify")
	}
	cb["approval_status"] = "rejected"
	if c.VerifyDirectDebitBankApprovalCallbackData(cb, testSecret) {
		t.Fatal("tampered bank-approval callback must not verify")
	}
}

func TestDirectDebitTransactionCallbackRoundTrip(t *testing.T) {
	c := New("test-token")
	fields := map[string]string{
		"record_type":              "dd_transaction",
		"batch_number":             "B1",
		"mandate_id":               "mdt_1",
		"mandate_reference_number": "MREF1",
		"transaction_id":           "trx_1",
		"datetime":                 "2026-01-01 12:00:00",
		"reference_number":         "REF1",
		"amount":                   "10.00",
		"status":                   "3",
		"status_description":       "Approved",
		"cycle":                    "1",
	}
	cb := withChecksum(c, fields)
	if !c.VerifyDirectDebitTransactionCallbackData(cb, testSecret) {
		t.Fatal("expected valid dd-transaction callback to verify")
	}
	cb["cycle"] = "2"
	if c.VerifyDirectDebitTransactionCallbackData(cb, testSecret) {
		t.Fatal("tampered dd-transaction callback must not verify")
	}
}

// TestDirectDebitAuthorizationIncludesApplicationType is the critical regression
// test: the authorization verifier MUST sign application_type.
func TestDirectDebitAuthorizationIncludesApplicationType(t *testing.T) {
	c := New("test-token")
	fields := map[string]string{
		"record_type":               "authorization",
		"transaction_id":            "trx_1",
		"mandate_id":                "mdt_1",
		"application_type":          "01",
		"exchange_reference_number": "REF1",
		"exchange_transaction_id":   "EX1",
		"order_number":              "ORD1",
		"currency":                  "MYR",
		"amount":                    "10.00",
		"payer_name":                "John Doe",
		"payer_email":               "john@example.com",
		"payer_bank_name":           "Test Bank",
		"status":                    "3",
		"status_description":        "Approved",
		"datetime":                  "2026-01-01 12:00:00",
	}
	cb := withChecksum(c, fields)
	if !c.VerifyDirectDebitAuthorizationCallbackData(cb, testSecret) {
		t.Fatal("expected valid authorization callback to verify")
	}

	// A callback missing application_type must NOT verify against a signature
	// computed over the full payload.
	without := CallbackData{}
	for k, v := range cb {
		without[k] = v
	}
	delete(without, "application_type")
	if c.VerifyDirectDebitAuthorizationCallbackData(without, testSecret) {
		t.Fatal("authorization callback missing application_type must not verify")
	}

	// Tamper check.
	cb["amount"] = "99.00"
	if c.VerifyDirectDebitAuthorizationCallbackData(cb, testSecret) {
		t.Fatal("tampered authorization callback must not verify")
	}
}

func TestMissingChecksumReturnsFalse(t *testing.T) {
	c := New("test-token")
	cb := CallbackData{
		"record_type":  "pre_transaction",
		"order_number": "ORD1",
	}
	if c.VerifyPreTransactionCallbackData(cb, testSecret) {
		t.Fatal("callback without a checksum must not verify")
	}
}
