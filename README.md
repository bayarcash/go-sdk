# Bayarcash Payment Gateway Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/bayarcash/go-sdk.svg)](https://pkg.go.dev/github.com/bayarcash/go-sdk)
[![Go Report Card](https://goreportcard.com/badge/github.com/bayarcash/go-sdk)](https://goreportcard.com/report/github.com/bayarcash/go-sdk)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

The [Bayarcash](https://bayarcash.com/) SDK provides an idiomatic Go interface for interacting with Bayarcash's Payment Gateway API. It supports both API **v2** (default) and **v3**, with additional query features available in v3. It is a feature-parity port of the official Bayarcash PHP SDK and depends only on the Go standard library.

📖 **API documentation:** [pkg.go.dev/github.com/bayarcash/go-sdk](https://pkg.go.dev/github.com/bayarcash/go-sdk)

## Table of Contents

- [Requirements](#requirements)
- [Installation](#installation)
- [Getting Started](#getting-started)
  - [Configuration](#configuration)
- [Quick Start: Accept a Payment](#quick-start-accept-a-payment)
- [Payment Channels](#payment-channels)
- [Creating a Payment Intent](#creating-a-payment-intent)
- [Handling Callbacks](#handling-callbacks)
- [Payment & Transaction Status](#payment--transaction-status)
- [Transactions](#transactions)
- [FPX Direct Debit](#fpx-direct-debit)
- [Manual Bank Transfer](#manual-bank-transfer)
- [Portals & FPX Banks](#portals--fpx-banks)
- [Error Handling](#error-handling)
- [Response Objects](#response-objects)
- [Security Recommendations](#security-recommendations)
- [Support](#support)

## Requirements

- Go 1.21 or newer
- No external dependencies (standard library only)

## Installation

```bash
go get github.com/bayarcash/go-sdk
```

```go
import bayarcash "github.com/bayarcash/go-sdk"
```

You will need two credentials from your Bayarcash console:

- **API token** — used to authenticate SDK requests.
- **API secret key** — used to generate request checksums and verify callbacks.

## Getting Started

```go
client := bayarcash.New("YOUR_API_TOKEN",
    bayarcash.WithSecretKey("YOUR_API_SECRET_KEY"),
    bayarcash.WithSandbox(true), // remove in production
)
```

Every request method takes a `context.Context` as its first argument.

### Configuration

Configuration can be supplied as functional options to `New`:

```go
client := bayarcash.New("YOUR_API_TOKEN",
    bayarcash.WithSecretKey("YOUR_API_SECRET_KEY"),
    bayarcash.WithSandbox(true),          // switch to the sandbox environment
    bayarcash.WithAPIVersion("v3"),       // "v2" (default) or "v3"
    bayarcash.WithTimeout(60*time.Second), // request timeout (default 30s)
)
```

…or applied fluently after construction (call these **before** making requests):

```go
client.UseSandbox().SetAPIVersion("v3").SetTimeout(60 * time.Second)
client.GetAPIVersion() // read back the current version
```

> Omit `WithSandbox(true)` / `UseSandbox()` in production to hit the live gateway.

The base URIs used per environment and version are:

| Version | Production | Sandbox |
|---|---|---|
| v2 | `https://console.bayar.cash/api/v2/` | `https://console.bayarcash-sandbox.com/api/v2/` |
| v3 | `https://api.console.bayar.cash/v3/` | `https://api.console.bayarcash-sandbox.com/v3/` |

## Quick Start: Accept a Payment

A complete FPX payment flow, from creating the payment to verifying the result:

```go
package main

import (
    "context"
    "log"

    bayarcash "github.com/bayarcash/go-sdk"
)

func main() {
    client := bayarcash.New("YOUR_API_TOKEN",
        bayarcash.WithSecretKey("YOUR_API_SECRET_KEY"),
        bayarcash.WithSandbox(true),
    )

    // 1. Build the payment request
    req := bayarcash.PaymentIntentRequest{
        PortalKey:            "your_portal_key",
        PaymentChannel:       []int{bayarcash.FPX},
        OrderNumber:          "INV-1001",
        Amount:               "10.00",
        PayerName:            "Ahmad bin Abdullah",
        PayerEmail:           "ahmad@example.com",
        PayerTelephoneNumber: "0123456789",
        ReturnURL:            "https://your-site.com/payment/return",
        CallbackURL:          "https://your-site.com/payment/callback",
    }

    // 2. Sign it (recommended). Passing "" uses the client's configured secret key.
    req.Checksum = client.CreatePaymentIntentChecksumValue("", req)

    // 3. Create the payment intent and redirect the payer to Bayarcash
    intent, err := client.CreatePaymentIntent(context.Background(), req)
    if err != nil {
        log.Fatal(err)
    }
    log.Println("Redirect the payer to:", *intent.URL)
}
```

After payment, Bayarcash calls your `CallbackURL` (server-to-server) and redirects the payer to your `ReturnURL`. Verify both — see [Handling Callbacks](#handling-callbacks).

## Payment Channels

Pass one (or several) of these constants as `PaymentChannel`:

```go
bayarcash.FPX             // 1  FPX Online Banking
bayarcash.ManualTransfer  // 2  Manual Bank Transfer
bayarcash.FpxDirectDebit  // 3  FPX Direct Debit
bayarcash.FpxLineOfCredit // 4  FPX Line of Credit
bayarcash.DuitNowDOBW     // 5  DuitNow Online Banking
bayarcash.DuitNowQR       // 6  DuitNow QR
bayarcash.SPayLater       // 7  ShopeePayLater
bayarcash.BoostPayFlex    // 8  Boost PayFlex
bayarcash.QRISOB          // 9  QRIS Online Banking
bayarcash.QRISWallet      // 10 QRIS Wallet
bayarcash.NETS            // 11 NETS
bayarcash.CreditCard      // 12 Credit Card
bayarcash.Alipay          // 13 Alipay
bayarcash.WeChatPay       // 14 WeChat Pay
bayarcash.PromptPay       // 15 PromptPay
bayarcash.TouchNGo        // 16 Touch 'n Go eWallet
bayarcash.BoostWallet     // 17 Boost Wallet
bayarcash.GrabPay         // 18 GrabPay
bayarcash.GrabPL          // 19 Grab PayLater
bayarcash.ShopeePay       // 21 ShopeePay (id 20 is intentionally unused)
```

## Creating a Payment Intent

```go
intent, err := client.CreatePaymentIntent(ctx, req)
```

**Request fields (`PaymentIntentRequest`):**

| Field | Required | Description |
|---|---|---|
| `PortalKey` | ✅ | Your portal key. |
| `OrderNumber` | ✅ | Your reference. Max 30 chars. |
| `Amount` | ✅ | String with up to 2 decimals, e.g. `"10.00"`. |
| `PayerName` | ✅ | Max 150 chars. |
| `PayerEmail` | ✅ | Valid email, max 250 chars. |
| `PaymentChannel` | ➖ | `[]int` of `bayarcash.*` channel ids. If empty, the payer chooses on the Bayarcash page. |
| `PayerTelephoneNumber` | ➖ | Required for e-wallet / DuitNow channels. |
| `ReturnURL` | ➖ | Where the payer's browser is redirected after payment. |
| `CallbackURL` | ➖ | Server-to-server notification URL. |
| `AutosubmitForm` | ➖ | FPX only. Sends the payer straight to their bank. See below. |
| `PayerBankCode` | ➖ | Required with `AutosubmitForm`. A `BankCode` from `FpxBanksList`. |
| `Metadata` | ➖ | `map[string]string` echoed back to you. |
| `Checksum` | ➖ | Recommended. See below. |

### Sending the payer straight to their bank (FPX)

If your site shows its own bank list, pass the payer's choice so the Bayarcash page goes directly to that bank's login instead of asking again:

```go
req := bayarcash.PaymentIntentRequest{
    // ...required fields as above
    PaymentChannel: []int{bayarcash.FPX},
    AutosubmitForm: true,
    PayerBankCode:  "ABB0233", // BankCode from client.FpxBanksList(ctx)
}
```

`PaymentChannel` must be FPX alone; with any other channel the API ignores `AutosubmitForm` and shows the bank picker. These two fields are not part of the checksum.

### Checksum

The checksum protects the request from tampering. Generate it **after** building the request and assign it:

```go
req.Checksum = client.CreatePaymentIntentChecksumValue("", req)
```

The checksum is computed (HMAC-SHA256) from `PaymentChannel`, `OrderNumber`, `Amount`, `PayerName`, and `PayerEmail`. Passing an empty secret key uses the one configured on the client.

## Handling Callbacks

Bayarcash sends **two kinds** of notification. Always verify them with your API secret key before trusting the data. Build a `CallbackData` from the incoming form or query values:

```go
// From an *http.Request:
_ = r.ParseForm()
data := bayarcash.CallbackData{}
for k := range r.Form {
    data[k] = r.Form.Get(k)
}

// Transaction callback (sent to your CallbackURL)
if client.VerifyTransactionCallbackData(data, "") {
    // Data is authentic — safe to process.
}

// Payer redirect (sent to your ReturnURL)
if client.VerifyReturnUrlCallbackData(data, "") {
    // ...
}

// Pre-transaction callback (sent before the transaction record)
if client.VerifyPreTransactionCallbackData(data, "") {
    // ...
}
```

Each verifier returns `true` only when the checksum matches (compared in constant time). See [FPX Direct Debit](#fpx-direct-debit) for mandate-specific callback verifiers.

## Payment & Transaction Status

Transaction status is an integer code. Use the helpers instead of hardcoding numbers:

```go
bayarcash.FpxStatusNew       // 0
bayarcash.FpxStatusPending   // 1
bayarcash.FpxStatusFailed    // 2
bayarcash.FpxStatusSuccess   // 3
bayarcash.FpxStatusCancelled // 4

bayarcash.FpxStatusText(bayarcash.FpxStatusSuccess) // "Successful"
```

DuitNow DOBW (`DobwStatusText`) and FPX Direct Debit (`DirectDebitStatusText`) have their own status helpers.

## Transactions

```go
// Get a single transaction (v2 and v3)
tx, err := client.GetTransaction(ctx, "transaction_id")
```

The following query helpers require **API v3** and return an error on v2:

```go
client.SetAPIVersion("v3")

list, err := client.GetAllTransactions(ctx, bayarcash.TransactionFilters{
    OrderNumber:             "INV-1001",
    Status:                  "3",
    PaymentChannel:          bayarcash.FPX,
    ExchangeReferenceNumber: "REF123",
    PayerEmail:              "ahmad@example.com",
})
// list.Data => []Transaction, list.Meta => pagination meta

byOrder, _   := client.GetTransactionByOrderNumber(ctx, "INV-1001")
byEmail, _   := client.GetTransactionsByPayerEmail(ctx, "ahmad@example.com")
byStatus, _  := client.GetTransactionsByStatus(ctx, "3")
byChannel, _ := client.GetTransactionsByPaymentChannel(ctx, bayarcash.FPX)
byRef, _     := client.GetTransactionByReferenceNumber(ctx, "REF123") // *Transaction or nil

// Get a payment intent by id (v3 only)
intent, _ := client.GetPaymentIntent(ctx, "payment_intent_id")

// Cancel a payment intent (v3 only)
_, _ = client.CancelPaymentIntent(ctx, "payment_intent_id")
```

## FPX Direct Debit

FPX Direct Debit lets you set up a recurring mandate and later maintain or terminate it.

```go
// Payer ID type
bayarcash.PayerIDTypeNRIC                 // 1 (New IC)
bayarcash.PayerIDTypeOldIC                // 2
bayarcash.PayerIDTypePassport             // 3
bayarcash.PayerIDTypeBusinessRegistration // 4
bayarcash.PayerIDTypeOthers               // 5

// Frequency mode
bayarcash.FrequencyModeDaily   // "DL"
bayarcash.FrequencyModeWeekly  // "WK"
bayarcash.FrequencyModeMonthly // "MT"
bayarcash.FrequencyModeYearly  // "YR"
```

### 1. Enrolment

```go
req := bayarcash.DirectDebitEnrolmentRequest{
    PortalKey:            "your_portal_key",
    OrderNumber:          "DD-1001",
    Amount:               "10.00",
    PayerName:            "Ahmad bin Abdullah",
    PayerIDType:          bayarcash.PayerIDTypeNRIC,
    PayerID:              "900101011234",
    PayerEmail:           "ahmad@example.com",
    PayerTelephoneNumber: "0123456789",
    ApplicationReason:    "Monthly subscription",
    FrequencyMode:        bayarcash.FrequencyModeMonthly,
    EffectiveDate:        "2026-08-01", // optional
    ExpiryDate:           "2027-08-01", // optional
    ReturnURL:            "https://your-site.com/mandate/return",
}
req.Checksum = client.CreateFpxDirectDebitEnrolmentChecksumValue("", req)

mandate, err := client.CreateFpxDirectDebitEnrollment(ctx, req)
// redirect the payer to *mandate.URL
```

### 2. Maintenance

```go
req := bayarcash.DirectDebitMaintenanceRequest{
    Amount:               "15.00",
    PayerEmail:           "ahmad@example.com",
    PayerTelephoneNumber: "0123456789",
    ApplicationReason:    "Update amount",
    FrequencyMode:        bayarcash.FrequencyModeMonthly,
}
req.Checksum = client.CreateFpxDirectDebitMaintenanceChecksumValue("", req)

mandate, err := client.CreateFpxDirectDebitMaintenance(ctx, mandateID, req)
```

### 3. Termination

```go
mandate, err := client.CreateFpxDirectDebitTermination(ctx, mandateID,
    bayarcash.DirectDebitTerminationRequest{ApplicationReason: "Customer cancelled"},
)
```

### Retrieving mandates & verifying mandate callbacks

```go
mandate, _     := client.GetFpxDirectDebit(ctx, mandateID)
transaction, _ := client.GetFpxDirectDebitTransaction(ctx, transactionID)

// Mandate callback verifiers
client.VerifyDirectDebitBankApprovalCallbackData(data, "")
client.VerifyDirectDebitAuthorizationCallbackData(data, "") // signs application_type
client.VerifyDirectDebitTransactionCallbackData(data, "")
```

## Manual Bank Transfer

Submit a manual (offline) bank transfer with proof of payment:

```go
res, err := client.CreateManualBankTransfer(ctx, bayarcash.ManualBankTransferRequest{
    PortalKey:                 "your_portal_key",
    PaymentGateway:            bayarcash.ManualTransfer, // must be 2
    OrderNo:                   "MT-1001",
    OrderAmount:               "10.00",
    BuyerName:                 "Ahmad bin Abdullah",
    BuyerEmail:                "ahmad@example.com",
    BuyerTelNo:                "0123456789", // optional
    MerchantBankName:          "Maybank",
    MerchantBankAccount:       "1234567890",
    MerchantBankAccountHolder: "Your Company Sdn Bhd",
    BankTransferType:          "Internet Banking",
    BankTransferNotes:         "Payment for order MT-1001",
    BankTransferDate:          "2026-07-22",             // optional, defaults to today
    ProofOfPayment:            "/path/to/receipt.jpg",   // jpeg/png/gif/pdf
}, false /* allowRedirect */)
```

The `*ManualBankTransferResult` reports how the gateway responded: an HTML form (`res.Success`, `res.FormData`, `res.ReturnURL`), a JSON body (`res.JSON`), a raw body (`res.Raw`), or an unfollowed redirect (`res.IsRedirect`, `res.RedirectURL`, `res.Location`).

Update the status of an existing transfer:

```go
_, err := client.UpdateManualBankTransferStatus(ctx, "ref_no_here",
    strconv.Itoa(bayarcash.FpxStatusSuccess), "10.00")
```

## Portals & FPX Banks

```go
portals, _  := client.GetPortals(ctx)              // all portals for your account
channels, _ := client.GetChannels(ctx, "portal_key") // payment channels for a portal
banks, _    := client.FpxBanksList(ctx)            // FPX banks (for a bank selector)
```

## Error Handling

Failed API calls return typed errors. Use `errors.As` to handle them:

```go
intent, err := client.CreatePaymentIntent(ctx, req)
if err != nil {
    var ve *bayarcash.ValidationError
    var nf *bayarcash.NotFoundError
    var rl *bayarcash.RateLimitError
    var fa *bayarcash.FailedActionError
    switch {
    case errors.As(err, &ve):
        // 422 — invalid data; ve.Errors holds the details
    case errors.As(err, &nf):
        // 404 — resource not found
    case errors.As(err, &rl):
        // 429 — too many requests; rl.ResetsAt is a unix timestamp or nil
    case errors.As(err, &fa):
        // 400 — request failed; fa.Message has the reason
    default:
        // other non-2xx -> *bayarcash.APIError
    }
}
```

| Error | HTTP | Meaning |
|---|---|---|
| `*ValidationError` | 422 | Invalid data. `Errors` holds the decoded error body. |
| `*FailedActionError` | 400 | Request failed. `Message` has the reason. |
| `*NotFoundError` | 404 | Resource not found. |
| `*RateLimitError` | 429 | Rate limited. `ResetsAt` holds the reset time. |
| `*APIError` | other | Generic API error with `StatusCode` and `Body`. |
| `*TimeoutError` | — | Returned by the optional `Retry` helper after a timeout. |

## Response Objects

API methods return typed structs. Fields the API omits are `nil` (pointers). Numeric-or-string fields (ids, amounts, statuses) use `FlexString`, which decodes tolerantly and exposes `.String()` and `.Float64()`.

**`*PaymentIntent`** (from `CreatePaymentIntent` / `GetPaymentIntent`)

```go
*intent.URL          // checkout URL to redirect the payer to
intent.ID            // *FlexString
intent.Status        // *FlexString
intent.Amount        // *FlexString ( .Float64() available )
*intent.OrderNumber
*intent.PayerName
*intent.PayerEmail
```

**`*Transaction`** (from `GetTransaction` / transaction queries)

```go
tx.ID                       // *FlexString
tx.Status                   // *FlexString (status code — see Fpx constants)
*tx.StatusDescription
tx.Amount                   // *FlexString
*tx.OrderNumber
*tx.ExchangeReferenceNumber
*tx.PayerName
*tx.PayerEmail
```

## Security Recommendations

1. Always send a `Checksum` with payment and mandate requests.
2. Verify **every** callback with the provided verification methods before acting on it.
3. Store and check transaction ids to prevent duplicate processing.
4. Use HTTPS for your `ReturnURL` and `CallbackURL`.
5. Keep your API token and secret key out of source control.

## API Documentation

For full API details, see the [Official Bayarcash API Documentation](https://api.webimpian.support/bayarcash).

## Support

For support questions, contact Bayarcash support or open an issue in this repository.

## License

Open-sourced software licensed under the [MIT license](LICENSE).
