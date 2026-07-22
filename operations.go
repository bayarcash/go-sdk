package bayarcash

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// ensureV3 returns an error when the client is not configured for API v3.
func (c *Client) ensureV3(method string) error {
	if c.apiVersion != "v3" {
		return fmt.Errorf("bayarcash: the %s method is only available for API version v3", method)
	}
	return nil
}

// FpxBanksList returns the list of FPX banks.
func (c *Client) FpxBanksList(ctx context.Context) ([]FpxBank, error) {
	body, err := c.get(ctx, "banks")
	if err != nil {
		return nil, err
	}
	return decodeList[FpxBank](body)
}

// GetPortals returns the portals for your account.
func (c *Client) GetPortals(ctx context.Context) ([]Portal, error) {
	body, err := c.get(ctx, "portals")
	if err != nil {
		return nil, err
	}
	return decodeList[Portal](body)
}

// GetChannels returns the payment channels available for the portal identified
// by portalKey, or an empty slice when no such portal exists.
func (c *Client) GetChannels(ctx context.Context, portalKey string) ([]map[string]any, error) {
	portals, err := c.GetPortals(ctx)
	if err != nil {
		return nil, err
	}
	for _, portal := range portals {
		if portal.PortalKey != nil && *portal.PortalKey == portalKey {
			return portal.PaymentChannels, nil
		}
	}
	return []map[string]any{}, nil
}

// CreatePaymentIntent creates a new payment intent.
func (c *Client) CreatePaymentIntent(ctx context.Context, req PaymentIntentRequest) (*PaymentIntent, error) {
	body, err := c.postForm(ctx, "payment-intents", req.toValues())
	if err != nil {
		return nil, err
	}
	var pi PaymentIntent
	if err := json.Unmarshal(body, &pi); err != nil {
		return nil, err
	}
	return &pi, nil
}

// GetTransaction returns a single transaction by id (available on v2 and v3).
func (c *Client) GetTransaction(ctx context.Context, id string) (*Transaction, error) {
	body, err := c.get(ctx, "transactions/"+id)
	if err != nil {
		return nil, err
	}
	var t Transaction
	if err := json.Unmarshal(body, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

// GetPaymentIntent returns a payment intent by id (v3 only).
func (c *Client) GetPaymentIntent(ctx context.Context, paymentIntentID string) (*PaymentIntent, error) {
	if err := c.ensureV3("getPaymentIntent"); err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "payment-intents/"+paymentIntentID)
	if err != nil {
		return nil, err
	}
	var pi PaymentIntent
	if err := json.Unmarshal(body, &pi); err != nil {
		return nil, err
	}
	return &pi, nil
}

// CancelPaymentIntent cancels a payment intent by id (v3 only).
func (c *Client) CancelPaymentIntent(ctx context.Context, paymentIntentID string) (*PaymentIntent, error) {
	if err := c.ensureV3("cancelPaymentIntent"); err != nil {
		return nil, err
	}
	body, err := c.deleteForm(ctx, "payment-intents/"+paymentIntentID, nil)
	if err != nil {
		return nil, err
	}
	var pi PaymentIntent
	if err := json.Unmarshal(body, &pi); err != nil {
		return nil, err
	}
	return &pi, nil
}

// GetAllTransactions returns transactions matching the given filters (v3 only).
func (c *Client) GetAllTransactions(ctx context.Context, filters TransactionFilters) (*TransactionList, error) {
	if err := c.ensureV3("getAllTransactions"); err != nil {
		return nil, err
	}
	endpoint := "transactions"
	if q := filters.values(); len(q) > 0 {
		endpoint += "?" + q.Encode()
	}
	body, err := c.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	list := &TransactionList{}
	_ = json.Unmarshal(body, list)
	if list.Meta == nil {
		list.Meta = map[string]any{}
	}
	return list, nil
}

// GetTransactionByOrderNumber returns transactions with the given order number
// (v3 only).
func (c *Client) GetTransactionByOrderNumber(ctx context.Context, orderNumber string) ([]Transaction, error) {
	if err := c.ensureV3("getTransactionByOrderNumber"); err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "transactions?order_number="+orderNumber)
	if err != nil {
		return nil, err
	}
	return decodeTransactionData(body), nil
}

// GetTransactionsByPayerEmail returns transactions for the given payer email
// (v3 only).
func (c *Client) GetTransactionsByPayerEmail(ctx context.Context, email string) ([]Transaction, error) {
	if err := c.ensureV3("getTransactionsByPayerEmail"); err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "transactions?payer_email="+url.QueryEscape(email))
	if err != nil {
		return nil, err
	}
	return decodeTransactionData(body), nil
}

// GetTransactionsByStatus returns transactions with the given status (v3 only).
func (c *Client) GetTransactionsByStatus(ctx context.Context, status string) ([]Transaction, error) {
	if err := c.ensureV3("getTransactionsByStatus"); err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "transactions?status="+status)
	if err != nil {
		return nil, err
	}
	return decodeTransactionData(body), nil
}

// GetTransactionsByPaymentChannel returns transactions for the given payment
// channel (v3 only).
func (c *Client) GetTransactionsByPaymentChannel(ctx context.Context, channel int) ([]Transaction, error) {
	if err := c.ensureV3("getTransactionsByPaymentChannel"); err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "transactions?payment_channel="+strconv.Itoa(channel))
	if err != nil {
		return nil, err
	}
	return decodeTransactionData(body), nil
}

// GetTransactionByReferenceNumber returns a single transaction by exchange
// reference number, or nil when none matches (v3 only).
func (c *Client) GetTransactionByReferenceNumber(ctx context.Context, referenceNumber string) (*Transaction, error) {
	if err := c.ensureV3("getTransactionByReferenceNumber"); err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "transactions?exchange_reference_number="+url.QueryEscape(referenceNumber))
	if err != nil {
		return nil, err
	}
	data := decodeTransactionData(body)
	if len(data) == 0 {
		return nil, nil
	}
	return &data[0], nil
}

// CreateFpxDirectDebitEnrollment creates an FPX Direct Debit enrolment (mandate).
func (c *Client) CreateFpxDirectDebitEnrollment(ctx context.Context, req DirectDebitEnrolmentRequest) (*FpxDirectDebitApplication, error) {
	body, err := c.postForm(ctx, "mandates", req.toValues())
	if err != nil {
		return nil, err
	}
	return decodeApplication(body)
}

// CreateFpxDirectDebitMaintenance updates (maintains) an existing FPX Direct
// Debit mandate.
func (c *Client) CreateFpxDirectDebitMaintenance(ctx context.Context, mandateID string, req DirectDebitMaintenanceRequest) (*FpxDirectDebitApplication, error) {
	body, err := c.putForm(ctx, "mandates/"+mandateID, req.toValues())
	if err != nil {
		return nil, err
	}
	return decodeApplication(body)
}

// CreateFpxDirectDebitTermination terminates an existing FPX Direct Debit
// mandate.
func (c *Client) CreateFpxDirectDebitTermination(ctx context.Context, mandateID string, req DirectDebitTerminationRequest) (*FpxDirectDebitApplication, error) {
	body, err := c.deleteForm(ctx, "mandates/"+mandateID, req.toValues())
	if err != nil {
		return nil, err
	}
	return decodeApplication(body)
}

// GetFpxDirectDebitTransaction returns an FPX Direct Debit transaction by id.
func (c *Client) GetFpxDirectDebitTransaction(ctx context.Context, id string) (*Transaction, error) {
	body, err := c.get(ctx, "mandates/transactions/"+id)
	if err != nil {
		return nil, err
	}
	var t Transaction
	if err := json.Unmarshal(body, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

// GetFpxDirectDebitransaction is a misspelled alias kept for parity with the PHP
// SDK.
//
// Deprecated: use GetFpxDirectDebitTransaction.
func (c *Client) GetFpxDirectDebitransaction(ctx context.Context, id string) (*Transaction, error) {
	return c.GetFpxDirectDebitTransaction(ctx, id)
}

// GetFpxDirectDebit returns an FPX Direct Debit mandate by id.
func (c *Client) GetFpxDirectDebit(ctx context.Context, id string) (*FpxDirectDebitMandate, error) {
	body, err := c.get(ctx, "mandates/"+id)
	if err != nil {
		return nil, err
	}
	var m FpxDirectDebitMandate
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func decodeApplication(body []byte) (*FpxDirectDebitApplication, error) {
	var a FpxDirectDebitApplication
	if err := json.Unmarshal(body, &a); err != nil {
		return nil, err
	}
	return &a, nil
}
