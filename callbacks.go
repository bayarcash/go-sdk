package bayarcash

import "crypto/subtle"

// CallbackData is a flat set of callback fields as received from Bayarcash
// (typically parsed from a form POST or a URL query). Build it from, e.g.,
// r.ParseForm() + r.PostForm, or r.URL.Query().
type CallbackData map[string]string

// Field lists signed by each callback type. The order is irrelevant to the
// checksum (the values are sorted by key before signing); the set of fields is
// what matters.
var (
	directDebitBankApprovalFields = []string{
		"record_type",
		"approval_date",
		"approval_status",
		"mandate_id",
		"mandate_reference_number",
		"order_number",
		"payer_bank_code_hashed",
		"payer_bank_code",
		"payer_bank_account_no",
		"application_type",
	}

	// directDebitAuthorizationFields deliberately includes application_type,
	// which the gateway signs. Omitting it makes every genuine authorization
	// callback fail verification.
	directDebitAuthorizationFields = []string{
		"record_type",
		"transaction_id",
		"mandate_id",
		"application_type",
		"exchange_reference_number",
		"exchange_transaction_id",
		"order_number",
		"currency",
		"amount",
		"payer_name",
		"payer_email",
		"payer_bank_name",
		"status",
		"status_description",
		"datetime",
	}

	directDebitTransactionFields = []string{
		"record_type",
		"batch_number",
		"mandate_id",
		"mandate_reference_number",
		"transaction_id",
		"datetime",
		"reference_number",
		"amount",
		"status",
		"status_description",
		"cycle",
	}

	transactionFields = []string{
		"record_type",
		"transaction_id",
		"exchange_reference_number",
		"exchange_transaction_id",
		"order_number",
		"currency",
		"amount",
		"payer_name",
		"payer_email",
		"payer_bank_name",
		"status",
		"status_description",
		"datetime",
	}

	returnURLFields = []string{
		"transaction_id",
		"exchange_reference_number",
		"exchange_transaction_id",
		"order_number",
		"currency",
		"amount",
		"payer_bank_name",
		"status",
		"status_description",
	}

	preTransactionFields = []string{
		"record_type",
		"exchange_reference_number",
		"order_number",
	}
)

// verifyCallback builds the checksum payload from the exact field list a
// verifier signs (missing fields default to ""), computes the HMAC and compares
// it against the callback's checksum in constant time.
func (c *Client) verifyCallback(callbackData CallbackData, secretKey string, fields []string) bool {
	payload := make(map[string]string, len(fields))
	for _, f := range fields {
		payload[f] = callbackData[f]
	}

	computed := computeChecksum(c.resolveSecret(secretKey), payload)
	provided := callbackData["checksum"]

	return subtle.ConstantTimeCompare([]byte(computed), []byte(provided)) == 1
}

// VerifyDirectDebitBankApprovalCallbackData verifies a direct-debit bank
// approval callback.
func (c *Client) VerifyDirectDebitBankApprovalCallbackData(callbackData CallbackData, secretKey string) bool {
	return c.verifyCallback(callbackData, secretKey, directDebitBankApprovalFields)
}

// VerifyDirectDebitAuthorizationCallbackData verifies a direct-debit
// authorization callback. The signed payload includes application_type.
func (c *Client) VerifyDirectDebitAuthorizationCallbackData(callbackData CallbackData, secretKey string) bool {
	return c.verifyCallback(callbackData, secretKey, directDebitAuthorizationFields)
}

// VerifyDirectDebitTransactionCallbackData verifies a direct-debit transaction
// callback.
func (c *Client) VerifyDirectDebitTransactionCallbackData(callbackData CallbackData, secretKey string) bool {
	return c.verifyCallback(callbackData, secretKey, directDebitTransactionFields)
}

// VerifyTransactionCallbackData verifies a transaction callback (sent to your
// callback_url).
func (c *Client) VerifyTransactionCallbackData(callbackData CallbackData, secretKey string) bool {
	return c.verifyCallback(callbackData, secretKey, transactionFields)
}

// VerifyReturnUrlCallbackData verifies a return-url callback (the payer
// redirect).
func (c *Client) VerifyReturnUrlCallbackData(callbackData CallbackData, secretKey string) bool {
	return c.verifyCallback(callbackData, secretKey, returnURLFields)
}

// VerifyPreTransactionCallbackData verifies a pre-transaction callback.
func (c *Client) VerifyPreTransactionCallbackData(callbackData CallbackData, secretKey string) bool {
	return c.verifyCallback(callbackData, secretKey, preTransactionFields)
}
