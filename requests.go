package bayarcash

import (
	"fmt"
	"net/url"
	"strconv"
)

// setStr adds key=val to v only when val is non-empty, mirroring the PHP SDK's
// behavior of only sending fields that are present.
func setStr(v url.Values, key, val string) {
	if val != "" {
		v.Set(key, val)
	}
}

// PaymentIntentRequest describes a payment intent to create. Build it, sign it
// with CreatePaymentIntentChecksumValue (setting Checksum), then pass it to
// CreatePaymentIntent.
type PaymentIntentRequest struct {
	PortalKey string
	// PaymentChannel is one or more channel ids (e.g. []int{FPX}). Optional; if
	// empty the payer chooses on the Bayarcash page.
	PaymentChannel       []int
	OrderNumber          string
	Amount               string // string with up to 2 decimals, e.g. "10.00"
	PayerName            string
	PayerEmail           string
	PayerTelephoneNumber string
	ReturnURL            string
	CallbackURL          string
	// AutosubmitForm skips the bank picker. FPX only, needs PayerBankCode.
	AutosubmitForm bool
	PayerBankCode  string // a BankCode from FpxBanksList
	// Metadata is echoed back by the gateway. Sent as metadata[key]=value.
	Metadata map[string]string
	Checksum string
	// Extra holds any additional fields to send verbatim.
	Extra map[string]string
}

func (r PaymentIntentRequest) toValues() url.Values {
	v := url.Values{}
	setStr(v, "portal_key", r.PortalKey)

	switch len(r.PaymentChannel) {
	case 0:
		// omitted — payer chooses
	case 1:
		v.Set("payment_channel", strconv.Itoa(r.PaymentChannel[0]))
	default:
		for i, ch := range r.PaymentChannel {
			v.Set(fmt.Sprintf("payment_channel[%d]", i), strconv.Itoa(ch))
		}
	}

	setStr(v, "order_number", r.OrderNumber)
	setStr(v, "amount", r.Amount)
	setStr(v, "payer_name", r.PayerName)
	setStr(v, "payer_email", r.PayerEmail)
	setStr(v, "payer_telephone_number", r.PayerTelephoneNumber)
	setStr(v, "return_url", r.ReturnURL)
	setStr(v, "callback_url", r.CallbackURL)
	if r.AutosubmitForm {
		v.Set("autosubmit_form", "1") // the API refuses "true"
	}
	setStr(v, "payer_bank_code", r.PayerBankCode)
	for k, val := range r.Metadata {
		v.Set("metadata["+k+"]", val)
	}
	setStr(v, "checksum", r.Checksum)
	for k, val := range r.Extra {
		v.Set(k, val)
	}
	return v
}

// DirectDebitEnrolmentRequest describes an FPX Direct Debit enrolment (mandate
// creation).
type DirectDebitEnrolmentRequest struct {
	PortalKey            string
	OrderNumber          string
	Amount               string
	PayerName            string
	PayerIDType          int // one of the PayerIDType* constants
	PayerID              string
	PayerEmail           string
	PayerTelephoneNumber string
	ApplicationReason    string
	FrequencyMode        string // one of the FrequencyMode* constants
	EffectiveDate        string // optional, "YYYY-MM-DD"
	ExpiryDate           string // optional, "YYYY-MM-DD"
	ReturnURL            string
	Checksum             string
	Extra                map[string]string
}

func (r DirectDebitEnrolmentRequest) toValues() url.Values {
	v := url.Values{}
	setStr(v, "portal_key", r.PortalKey)
	setStr(v, "order_number", r.OrderNumber)
	setStr(v, "amount", r.Amount)
	setStr(v, "payer_name", r.PayerName)
	v.Set("payer_id_type", strconv.Itoa(r.PayerIDType))
	setStr(v, "payer_id", r.PayerID)
	setStr(v, "payer_email", r.PayerEmail)
	setStr(v, "payer_telephone_number", r.PayerTelephoneNumber)
	setStr(v, "application_reason", r.ApplicationReason)
	setStr(v, "frequency_mode", r.FrequencyMode)
	setStr(v, "effective_date", r.EffectiveDate)
	setStr(v, "expiry_date", r.ExpiryDate)
	setStr(v, "return_url", r.ReturnURL)
	setStr(v, "checksum", r.Checksum)
	for k, val := range r.Extra {
		v.Set(k, val)
	}
	return v
}

// DirectDebitMaintenanceRequest describes an update to an existing FPX Direct
// Debit mandate.
type DirectDebitMaintenanceRequest struct {
	Amount               string
	PayerEmail           string
	PayerTelephoneNumber string
	ApplicationReason    string
	FrequencyMode        string
	Checksum             string
	Extra                map[string]string
}

func (r DirectDebitMaintenanceRequest) toValues() url.Values {
	v := url.Values{}
	setStr(v, "amount", r.Amount)
	setStr(v, "payer_email", r.PayerEmail)
	setStr(v, "payer_telephone_number", r.PayerTelephoneNumber)
	setStr(v, "application_reason", r.ApplicationReason)
	setStr(v, "frequency_mode", r.FrequencyMode)
	setStr(v, "checksum", r.Checksum)
	for k, val := range r.Extra {
		v.Set(k, val)
	}
	return v
}

// DirectDebitTerminationRequest describes a termination of an existing FPX
// Direct Debit mandate.
type DirectDebitTerminationRequest struct {
	ApplicationReason string
	Checksum          string
	Extra             map[string]string
}

func (r DirectDebitTerminationRequest) toValues() url.Values {
	v := url.Values{}
	setStr(v, "application_reason", r.ApplicationReason)
	setStr(v, "checksum", r.Checksum)
	for k, val := range r.Extra {
		v.Set(k, val)
	}
	return v
}

// ManualBankTransferRequest describes a manual (offline) bank transfer to
// submit. PaymentGateway must be 2 (ManualTransfer). ProofOfPayment, when set,
// is the path to a jpeg/png/gif/pdf file.
type ManualBankTransferRequest struct {
	PortalKey                 string
	PaymentGateway            int
	OrderNo                   string
	OrderAmount               string
	BuyerName                 string
	BuyerEmail                string
	BuyerTelNo                string
	MerchantBankName          string
	MerchantBankAccount       string
	MerchantBankAccountHolder string
	BankTransferType          string
	BankTransferNotes         string
	BankTransferDate          string // optional, "YYYY-MM-DD"; defaults to today
	ProofOfPayment            string // optional path to the proof-of-payment file
	Extra                     map[string]string
}

// TransactionFilters are the optional filters accepted by GetAllTransactions
// (v3 only). Empty fields are omitted; a PaymentChannel of 0 is omitted.
type TransactionFilters struct {
	OrderNumber             string
	Status                  string
	PaymentChannel          int
	ExchangeReferenceNumber string
	PayerEmail              string
}

func (f TransactionFilters) values() url.Values {
	v := url.Values{}
	setStr(v, "order_number", f.OrderNumber)
	setStr(v, "status", f.Status)
	if f.PaymentChannel != 0 {
		v.Set("payment_channel", strconv.Itoa(f.PaymentChannel))
	}
	setStr(v, "exchange_reference_number", f.ExchangeReferenceNumber)
	setStr(v, "payer_email", f.PayerEmail)
	return v
}
