// Package bayarcash is a Go SDK for the Bayarcash payment gateway API.
//
// It is an idiomatic, feature-parity port of the official Bayarcash PHP SDK,
// mirroring its public surface and behavior. Both API v2 (the default) and v3
// are supported, with the additional query features available on v3.
//
// # Getting started
//
//	client := bayarcash.New("YOUR_API_TOKEN",
//	    bayarcash.WithSecretKey("YOUR_API_SECRET_KEY"),
//	    bayarcash.WithSandbox(true), // omit in production
//	)
//
//	req := bayarcash.PaymentIntentRequest{
//	    PortalKey:      "your_portal_key",
//	    PaymentChannel: []int{bayarcash.FPX},
//	    OrderNumber:    "INV-1001",
//	    Amount:         "10.00",
//	    PayerName:      "Ahmad bin Abdullah",
//	    PayerEmail:     "ahmad@example.com",
//	}
//	req.Checksum = client.CreatePaymentIntentChecksumValue("", req)
//
//	intent, err := client.CreatePaymentIntent(context.Background(), req)
//	if err != nil {
//	    // handle typed errors: *ValidationError, *NotFoundError,
//	    // *FailedActionError, *RateLimitError, *APIError
//	}
//	// redirect the payer to *intent.URL
//
// # Checksums and callbacks
//
// All request signing and callback verification is HMAC-SHA256 over the payload
// values (sorted by key, joined with "|"), byte-compatible with the gateway.
// Callback verification uses a constant-time comparison.
//
// The SDK depends only on the Go standard library.
package bayarcash
