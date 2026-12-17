package bayarcash

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// newTestClient returns a client whose API base URI points at srv.
func newTestClient(srv *httptest.Server) *Client {
	c := New("test-token")
	c.baseURLOverride = srv.URL + "/"
	return c
}

func TestGetTransactionSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transactions/abc" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("missing bearer auth: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"abc","amount":"10.50","status":3,"order_number":"ORD1"}`))
	}))
	defer srv.Close()

	tx, err := newTestClient(srv).GetTransaction(context.Background(), "abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.ID == nil || tx.ID.String() != "abc" {
		t.Fatalf("id = %v", tx.ID)
	}
	if tx.Amount == nil || tx.Amount.String() != "10.50" {
		t.Fatalf("amount = %v", tx.Amount)
	}
	// status arrived as a JSON number; FlexString tolerates it.
	if tx.Status == nil || tx.Status.String() != "3" {
		t.Fatalf("status = %v", tx.Status)
	}
}

func TestValidationError422(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"error":{"amount":["The amount field is required."]}}`))
	}))
	defer srv.Close()

	_, err := newTestClient(srv).GetTransaction(context.Background(), "x")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T (%v)", err, err)
	}
	if _, ok := ve.Errors["error"]; !ok {
		t.Fatalf("expected 'error' key in validation errors, got %v", ve.Errors)
	}
}

func TestNotFoundError404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	}))
	defer srv.Close()

	_, err := newTestClient(srv).GetTransaction(context.Background(), "x")
	var nfe *NotFoundError
	if !errors.As(err, &nfe) {
		t.Fatalf("expected *NotFoundError, got %T (%v)", err, err)
	}
}

func TestFailedActionError400Message(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"message":"Bad request happened"}`))
	}))
	defer srv.Close()

	_, err := newTestClient(srv).GetTransaction(context.Background(), "x")
	var fae *FailedActionError
	if !errors.As(err, &fae) {
		t.Fatalf("expected *FailedActionError, got %T (%v)", err, err)
	}
	if fae.Message != "Bad request happened" {
		t.Fatalf("message = %q", fae.Message)
	}
}

func TestFailedActionError400ErrorKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"error":"Something went wrong"}`))
	}))
	defer srv.Close()

	_, err := newTestClient(srv).GetTransaction(context.Background(), "x")
	var fae *FailedActionError
	if !errors.As(err, &fae) || fae.Message != "Something went wrong" {
		t.Fatalf("expected error-key message, got %T %v", err, err)
	}
}

func TestFailedActionError400NonJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`plain text error`))
	}))
	defer srv.Close()

	_, err := newTestClient(srv).GetTransaction(context.Background(), "x")
	var fae *FailedActionError
	if !errors.As(err, &fae) || fae.Message != "plain text error" {
		t.Fatalf("expected raw-body message, got %T %v", err, err)
	}
}

func TestRateLimitError429(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-ratelimit-reset", "1700000000")
		w.WriteHeader(429)
	}))
	defer srv.Close()

	_, err := newTestClient(srv).GetTransaction(context.Background(), "x")
	var rle *RateLimitError
	if !errors.As(err, &rle) {
		t.Fatalf("expected *RateLimitError, got %T (%v)", err, err)
	}
	if rle.ResetsAt == nil || *rle.ResetsAt != 1700000000 {
		t.Fatalf("ResetsAt = %v", rle.ResetsAt)
	}
}

func TestGenericAPIError500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	_, err := newTestClient(srv).GetTransaction(context.Background(), "x")
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 500 || ae.Body != "boom" {
		t.Fatalf("expected *APIError{500,boom}, got %T %v", err, err)
	}
}

func TestCreatePaymentIntentSendsForm(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/payment-intents" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("content-type = %q", ct)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if r.PostForm.Get("order_number") != "INV-1001" {
			t.Errorf("order_number = %q", r.PostForm.Get("order_number"))
		}
		if r.PostForm.Get("payment_channel") != "1" {
			t.Errorf("payment_channel = %q", r.PostForm.Get("payment_channel"))
		}
		if r.PostForm.Get("amount") != "10.00" {
			t.Errorf("amount = %q", r.PostForm.Get("amount"))
		}
		if r.PostForm.Get("checksum") != "abc123" {
			t.Errorf("checksum = %q", r.PostForm.Get("checksum"))
		}
		if r.PostForm.Get("metadata[invoice]") != "INV-1001" {
			t.Errorf("metadata[invoice] = %q", r.PostForm.Get("metadata[invoice]"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"pi_1","url":"https://pay.example/redirect","status":"1","amount":"10.00"}`))
	}))
	defer srv.Close()

	req := PaymentIntentRequest{
		PortalKey:      "pk",
		PaymentChannel: []int{FPX},
		OrderNumber:    "INV-1001",
		Amount:         "10.00",
		PayerName:      "Ahmad bin Abdullah",
		PayerEmail:     "ahmad@example.com",
		Metadata:       map[string]string{"invoice": "INV-1001"},
		Checksum:       "abc123",
	}
	pi, err := newTestClient(srv).CreatePaymentIntent(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pi.URL == nil || *pi.URL != "https://pay.example/redirect" {
		t.Fatalf("url = %v", pi.URL)
	}
}

func TestMultiChannelPaymentIntentFormEncoding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("payment_channel[0]") != "1" || r.PostForm.Get("payment_channel[1]") != "5" {
			t.Errorf("expected indexed payment_channel, got form %v", r.PostForm)
		}
		_, _ = w.Write([]byte(`{"id":"pi_1"}`))
	}))
	defer srv.Close()

	req := PaymentIntentRequest{OrderNumber: "O", Amount: "1.00", PaymentChannel: []int{FPX, DuitNowDOBW}}
	if _, err := newTestClient(srv).CreatePaymentIntent(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAutosubmitFormSendsOneAndBankCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("autosubmit_form") != "1" {
			t.Errorf("autosubmit_form = %q, want \"1\": the API's boolean rule refuses \"true\"", r.PostForm.Get("autosubmit_form"))
		}
		if r.PostForm.Get("payer_bank_code") != "ABB0233" {
			t.Errorf("payer_bank_code = %q", r.PostForm.Get("payer_bank_code"))
		}
		_, _ = w.Write([]byte(`{"id":"pi_1"}`))
	}))
	defer srv.Close()

	req := PaymentIntentRequest{
		OrderNumber:    "O",
		Amount:         "1.00",
		PaymentChannel: []int{FPX},
		AutosubmitForm: true,
		PayerBankCode:  "ABB0233",
	}
	if _, err := newTestClient(srv).CreatePaymentIntent(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestV3OnlyMethodErrorsOnV2(t *testing.T) {
	c := New("test-token")
	if _, err := c.GetAllTransactions(context.Background(), TransactionFilters{}); err == nil {
		t.Fatal("expected error calling v3-only method on v2")
	}
}

func TestGetAllTransactionsV3(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transactions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("order_number") != "INV-1001" || q.Get("payment_channel") != "1" {
			t.Errorf("unexpected query %v", q)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"trx_1","order_number":"INV-1001"}],"meta":{"total":1}}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	c.SetAPIVersion("v3")
	list, err := c.GetAllTransactions(context.Background(), TransactionFilters{OrderNumber: "INV-1001", PaymentChannel: FPX})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list.Data) != 1 || list.Data[0].ID.String() != "trx_1" {
		t.Fatalf("unexpected data %+v", list.Data)
	}
	if list.Meta["total"] == nil {
		t.Fatalf("expected meta.total, got %v", list.Meta)
	}
}

func TestGetTransactionByReferenceNumberEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("exchange_reference_number") != "REF X" {
			t.Errorf("ref not decoded to raw value: %q", r.URL.Query().Get("exchange_reference_number"))
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	c.SetAPIVersion("v3")
	tx, err := c.GetTransactionByReferenceNumber(context.Background(), "REF X")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx != nil {
		t.Fatalf("expected nil transaction, got %+v", tx)
	}
}

func TestGetPortalsAndChannels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"portal_key":"pk1","portal_name":"Main","payment_channels":[{"name":"FPX","code":"fpx"}]}]}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	portals, err := c.GetPortals(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(portals) != 1 || portals[0].PortalKey == nil || *portals[0].PortalKey != "pk1" {
		t.Fatalf("unexpected portals %+v", portals)
	}

	channels, err := c.GetChannels(context.Background(), "pk1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(channels) != 1 || channels[0]["code"] != "fpx" {
		t.Fatalf("unexpected channels %+v", channels)
	}

	// Unknown portal -> empty slice.
	empty, err := c.GetChannels(context.Background(), "does-not-exist")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected empty channels, got %+v", empty)
	}
}

func TestFpxBanksList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/banks" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[{"bank_name":"Maybank","bank_code":"MBB0228","bank_availability":true}]`))
	}))
	defer srv.Close()

	banks, err := newTestClient(srv).FpxBanksList(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(banks) != 1 || banks[0].BankName == nil || *banks[0].BankName != "Maybank" {
		t.Fatalf("unexpected banks %+v", banks)
	}
	if banks[0].BankAvailability == nil || !banks[0].BankAvailability.Bool() {
		t.Fatalf("bank availability = %v", banks[0].BankAvailability)
	}
}

func TestDirectDebitTerminationDeleteBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/mandates/mdt_1" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		// net/http's ParseForm ignores DELETE bodies, so parse it manually.
		raw, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(raw))
		if form.Get("application_reason") != "Customer cancelled" {
			t.Errorf("application_reason = %q (raw body %q)", form.Get("application_reason"), string(raw))
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("content-type = %q", ct)
		}
		_, _ = w.Write([]byte(`{"url":"https://mandate/terminate","application_type":"03"}`))
	}))
	defer srv.Close()

	app, err := newTestClient(srv).CreateFpxDirectDebitTermination(context.Background(), "mdt_1", DirectDebitTerminationRequest{ApplicationReason: "Customer cancelled"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if app.URL == nil || *app.URL != "https://mandate/terminate" {
		t.Fatalf("url = %v", app.URL)
	}
}
