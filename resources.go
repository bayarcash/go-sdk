package bayarcash

import (
	"encoding/json"
	"strconv"
	"strings"
)

// FlexString is a string that decodes tolerantly from a JSON string, number, or
// boolean. The gateway occasionally returns numeric fields (ids, amounts,
// statuses) either quoted or unquoted; FlexString normalises both to their
// string form.
type FlexString string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexString) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		return nil
	}
	if s[0] == '"' {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		*f = FlexString(str)
		return nil
	}
	// number, bool, or other bare token — store its literal text.
	*f = FlexString(s)
	return nil
}

// String returns the underlying string.
func (f FlexString) String() string { return string(f) }

// Float64 parses the value as a float. It is convenient for amount fields.
func (f FlexString) Float64() (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(string(f)), 64)
}

// FlexBool is a bool that decodes tolerantly from a JSON bool, number, or
// string ("1"/"0", "true"/"false").
type FlexBool bool

// UnmarshalJSON implements json.Unmarshaler.
func (b *FlexBool) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	switch s {
	case "", "null":
		return nil
	case "true", `"true"`, "1", `"1"`:
		*b = true
		return nil
	case "false", `"false"`, "0", `"0"`, `""`:
		*b = false
		return nil
	}
	var v bool
	if err := json.Unmarshal(data, &v); err == nil {
		*b = FlexBool(v)
		return nil
	}
	var n float64
	if err := json.Unmarshal(data, &n); err == nil {
		*b = FlexBool(n != 0)
		return nil
	}
	// Unrecognised — leave as the zero value rather than failing the decode.
	return nil
}

// Bool returns the underlying bool.
func (b FlexBool) Bool() bool { return bool(b) }

// PaymentIntent is a payment intent returned by CreatePaymentIntent /
// GetPaymentIntent. Fields the API omits are nil.
type PaymentIntent struct {
	PayerName            *string     `json:"payer_name,omitempty"`
	PayerEmail           *string     `json:"payer_email,omitempty"`
	PayerTelephoneNumber *string     `json:"payer_telephone_number,omitempty"`
	OrderNumber          *string     `json:"order_number,omitempty"`
	Amount               *FlexString `json:"amount,omitempty"`
	URL                  *string     `json:"url,omitempty"`
	Type                 *string     `json:"type,omitempty"`
	ID                   *FlexString `json:"id,omitempty"`
	Status               *FlexString `json:"status,omitempty"`
	LastAttempt          any         `json:"last_attempt,omitempty"`
	PaidAt               *string     `json:"paid_at,omitempty"`
	Currency             *string     `json:"currency,omitempty"`
	Attempts             []any       `json:"attempts,omitempty"`
}

// Transaction is a transaction returned by GetTransaction and the v3 transaction
// queries. Fields the API omits are nil.
type Transaction struct {
	ID                      *FlexString    `json:"id,omitempty"`
	UpdatedAt               *string        `json:"updated_at,omitempty"`
	CreatedAt               *string        `json:"created_at,omitempty"`
	Datetime                *string        `json:"datetime,omitempty"`
	PayerName               *string        `json:"payer_name,omitempty"`
	PayerEmail              *string        `json:"payer_email,omitempty"`
	PayerTelephoneNumber    *string        `json:"payer_telephone_number,omitempty"`
	OrderNumber             *string        `json:"order_number,omitempty"`
	Currency                *string        `json:"currency,omitempty"`
	Amount                  *FlexString    `json:"amount,omitempty"`
	ExchangeReferenceNumber *string        `json:"exchange_reference_number,omitempty"`
	ExchangeTransactionID   *string        `json:"exchange_transaction_id,omitempty"`
	PayerBankName           *string        `json:"payer_bank_name,omitempty"`
	Status                  *FlexString    `json:"status,omitempty"`
	StatusDescription       *string        `json:"status_description,omitempty"`
	ReturnURL               *string        `json:"return_url,omitempty"`
	Metadata                map[string]any `json:"metadata,omitempty"`
	Payout                  map[string]any `json:"payout,omitempty"`
	PaymentGateway          map[string]any `json:"payment_gateway,omitempty"`
	Portal                  *string        `json:"portal,omitempty"`
	Merchant                map[string]any `json:"merchant,omitempty"`
	Mandate                 map[string]any `json:"mandate,omitempty"`
}

// TransactionList is the result of GetAllTransactions: the page of transactions
// plus the pagination meta.
type TransactionList struct {
	Data []Transaction  `json:"data"`
	Meta map[string]any `json:"meta"`
}

// Portal is a portal returned by GetPortals. Fields the API omits are nil.
type Portal struct {
	ID                                    *FlexString      `json:"id,omitempty"`
	CreatedAt                             *string          `json:"created_at,omitempty"`
	PortalKey                             *string          `json:"portal_key,omitempty"`
	PortalName                            *string          `json:"portal_name,omitempty"`
	WebsiteURL                            *string          `json:"website_url,omitempty"`
	TransactionNotificationEmail          *string          `json:"transaction_notification_email,omitempty"`
	SecondaryTransactionNotificationEmail *string          `json:"secondary_transaction_notification_email,omitempty"`
	CustomPaymentButtonText               *string          `json:"custom_payment_button_text,omitempty"`
	EnabledSmsOnSuccessfulTransaction     *int             `json:"enabled_sms_on_successful_transaction,omitempty"`
	SplitPaymentEnabled                   *FlexBool        `json:"split_payment_enabled,omitempty"`
	SplitPaymentMerchants                 []any            `json:"split_payment_merchants,omitempty"`
	PaymentChannels                       []map[string]any `json:"payment_channels,omitempty"`
	Merchant                              map[string]any   `json:"merchant,omitempty"`
	URL                                   *string          `json:"url,omitempty"`
	MerchantID                            *FlexString      `json:"merchant_id,omitempty"`
}

// FpxBank is an FPX bank returned by FpxBanksList. Fields the API omits are nil.
type FpxBank struct {
	BankName         *string   `json:"bank_name,omitempty"`
	BankDisplayName  *string   `json:"bank_display_name,omitempty"`
	BankCode         *string   `json:"bank_code,omitempty"`
	BankCodeHashed   *string   `json:"bank_code_hashed,omitempty"`
	BankAvailability *FlexBool `json:"bank_availability,omitempty"`
}

// FpxDirectDebitMandate is a mandate returned by GetFpxDirectDebit. Fields the
// API omits are nil.
type FpxDirectDebitMandate struct {
	ID                     *FlexString    `json:"id,omitempty"`
	UpdatedAt              *string        `json:"updated_at,omitempty"`
	MandateReferenceNumber *string        `json:"mandate_reference_number,omitempty"`
	OrderNumber            *string        `json:"order_number,omitempty"`
	ApplicationReason      *string        `json:"application_reason,omitempty"`
	FrequencyMode          *string        `json:"frequency_mode,omitempty"`
	FrequencyModeLabel     *string        `json:"frequency_mode_label,omitempty"`
	EffectiveDate          *string        `json:"effective_date,omitempty"`
	ExpiryDate             *string        `json:"expiry_date,omitempty"`
	Currency               *string        `json:"currency,omitempty"`
	Amount                 *FlexString    `json:"amount,omitempty"`
	PayerName              *string        `json:"payer_name,omitempty"`
	PayerID                *string        `json:"payer_id,omitempty"`
	PayerIDType            *int           `json:"payer_id_type,omitempty"`
	PayerBankAccountNumber *string        `json:"payer_bank_account_number,omitempty"`
	PayerEmail             *string        `json:"payer_email,omitempty"`
	PayerTelephoneNumber   *string        `json:"payer_telephone_number,omitempty"`
	Status                 *FlexString    `json:"status,omitempty"`
	StatusDescription      *string        `json:"status_description,omitempty"`
	ReturnURL              *string        `json:"return_url,omitempty"`
	Metadata               map[string]any `json:"metadata,omitempty"`
	Portal                 *string        `json:"portal,omitempty"`
	Merchant               map[string]any `json:"merchant,omitempty"`
}

// FpxDirectDebitApplication is the result of an enrolment, maintenance, or
// termination request. Fields the API omits are nil.
type FpxDirectDebitApplication struct {
	PayerName            *string     `json:"payer_name,omitempty"`
	PayerIDType          *int        `json:"payer_id_type,omitempty"`
	PayerID              *string     `json:"payer_id,omitempty"`
	PayerEmail           *string     `json:"payer_email,omitempty"`
	PayerTelephoneNumber *string     `json:"payer_telephone_number,omitempty"`
	OrderNumber          *string     `json:"order_number,omitempty"`
	Amount               *FlexString `json:"amount,omitempty"`
	ApplicationType      *string     `json:"application_type,omitempty"`
	ApplicationReason    *string     `json:"application_reason,omitempty"`
	FrequencyMode        *string     `json:"frequency_mode,omitempty"`
	EffectiveDate        *string     `json:"effective_date,omitempty"`
	ExpiryDate           *string     `json:"expiry_date,omitempty"`
	URL                  *string     `json:"url,omitempty"`
}

// decodeList decodes a JSON list that may arrive either as a bare array or
// wrapped in an object under a "data" key.
func decodeList[T any](body []byte) ([]T, error) {
	trimmed := strings.TrimSpace(string(body))
	if trimmed != "" && trimmed[0] == '{' {
		var wrapper struct {
			Data []T `json:"data"`
		}
		if err := json.Unmarshal(body, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Data, nil
	}
	var list []T
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// decodeTransactionData extracts the "data" array of a v3 transaction list,
// tolerating an absent key (returning an empty slice), matching the PHP SDK's
// `$response['data'] ?? []`.
func decodeTransactionData(body []byte) []Transaction {
	var wrapper struct {
		Data []Transaction `json:"data"`
	}
	_ = json.Unmarshal(body, &wrapper)
	return wrapper.Data
}
