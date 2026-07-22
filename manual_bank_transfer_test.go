package bayarcash

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validManualTransfer() ManualBankTransferRequest {
	return ManualBankTransferRequest{
		PortalKey:                 "pk",
		PaymentGateway:            ManualTransfer,
		OrderNo:                   "MT-1001",
		OrderAmount:               "10.00",
		BuyerName:                 "Ahmad bin Abdullah",
		BuyerEmail:                "ahmad@example.com",
		MerchantBankName:          "Maybank",
		MerchantBankAccount:       "1234567890",
		MerchantBankAccountHolder: "Company Sdn Bhd",
		BankTransferType:          "Internet Banking",
		BankTransferNotes:         "Payment for MT-1001",
	}
}

func newManualTestClient(srv *httptest.Server) *Client {
	c := New("test-token")
	c.manualBaseURLOverride = srv.URL
	return c
}

func TestManualTransferValidation(t *testing.T) {
	c := New("test-token")

	missing := validManualTransfer()
	missing.PortalKey = ""
	if _, err := c.CreateManualBankTransfer(context.Background(), missing, false); err == nil || !strings.Contains(err.Error(), "portal_key") {
		t.Fatalf("expected missing portal_key error, got %v", err)
	}

	badGateway := validManualTransfer()
	badGateway.PaymentGateway = 1
	if _, err := c.CreateManualBankTransfer(context.Background(), badGateway, false); err == nil || !strings.Contains(err.Error(), "payment gateway") {
		t.Fatalf("expected invalid gateway error, got %v", err)
	}

	badFile := validManualTransfer()
	badFile.ProofOfPayment = "/no/such/file.png"
	if _, err := c.CreateManualBankTransfer(context.Background(), badFile, false); err == nil || !strings.Contains(err.Error(), "Proof of payment file") {
		t.Fatalf("expected missing file error, got %v", err)
	}
}

func TestManualTransferMultipartUpload(t *testing.T) {
	// Prepare a temp proof-of-payment file.
	dir := t.TempDir()
	proof := filepath.Join(dir, "receipt.png")
	if err := os.WriteFile(proof, []byte("PNGDATA"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/manual-bank-transfer" {
			t.Errorf("path = %s", r.URL.Path)
		}
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
			t.Fatalf("expected multipart, got %q (%v)", r.Header.Get("Content-Type"), err)
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		sawProof := false
		fields := map[string]string{}
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("read part: %v", err)
			}
			data, _ := io.ReadAll(part)
			if part.FormName() == "proof_of_payment" {
				sawProof = true
				if part.FileName() != "receipt.png" {
					t.Errorf("filename = %q", part.FileName())
				}
				if ct := part.Header.Get("Content-Type"); ct != "image/png" {
					t.Errorf("proof content-type = %q", ct)
				}
				if string(data) != "PNGDATA" {
					t.Errorf("proof body = %q", string(data))
				}
			} else {
				fields[part.FormName()] = string(data)
			}
		}
		if !sawProof {
			t.Error("proof_of_payment part missing")
		}
		if fields["order_no"] != "MT-1001" || fields["payment_gateway"] != "2" {
			t.Errorf("unexpected fields %v", fields)
		}
		if fields["bank_transfer_date"] == "" {
			t.Error("bank_transfer_date should default to today")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"ref_no":"MT-1001"}`))
	}))
	defer srv.Close()

	req := validManualTransfer()
	req.ProofOfPayment = proof
	res, err := newManualTestClient(srv).CreateManualBankTransfer(context.Background(), req, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	obj, ok := res.JSON.(map[string]any)
	if !ok || obj["ref_no"] != "MT-1001" {
		t.Fatalf("unexpected JSON result %+v", res.JSON)
	}
}

func TestManualTransferHTMLFormResponse(t *testing.T) {
	html := `<form id="paymentForm" action="https://gateway/return" method="POST">` +
		`<input name="token" type="hidden" value="tok123">` +
		`<input name="order_no" type="hidden" value="MT-1001"></form>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	}))
	defer srv.Close()

	res, err := newManualTestClient(srv).CreateManualBankTransfer(context.Background(), validManualTransfer(), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Success {
		t.Fatal("expected Success=true for HTML form response")
	}
	if res.ReturnURL != "https://gateway/return" {
		t.Errorf("return url = %q", res.ReturnURL)
	}
	if res.FormData["form_id"] != "paymentForm" {
		t.Errorf("form_id = %q", res.FormData["form_id"])
	}
	if res.FormData["token"] != "tok123" || res.FormData["order_no"] != "MT-1001" {
		t.Errorf("hidden inputs not parsed: %v", res.FormData)
	}
}

func TestManualTransferRedirectNotFollowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://gateway/next")
		w.WriteHeader(http.StatusFound) // 302
		_, _ = w.Write([]byte("redirecting"))
	}))
	defer srv.Close()

	res, err := newManualTestClient(srv).CreateManualBankTransfer(context.Background(), validManualTransfer(), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsRedirect {
		t.Fatal("expected IsRedirect=true")
	}
	if res.Location != "https://gateway/next" {
		t.Errorf("location = %q", res.Location)
	}
	if res.RedirectURL != "redirecting" {
		t.Errorf("redirect body = %q", res.RedirectURL)
	}
}

func TestManualTransferErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"message":"Validation failed"}`))
	}))
	defer srv.Close()

	_, err := newManualTestClient(srv).CreateManualBankTransfer(context.Background(), validManualTransfer(), false)
	if err == nil || err.Error() != "Validation failed" {
		t.Fatalf("expected 'Validation failed' error, got %v", err)
	}
}

func TestUpdateManualBankTransferStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/manual-bank-transfer/update-status" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("content-type = %q", ct)
		}
		_ = r.ParseForm()
		if r.PostForm.Get("ref_no") != "MT-1001" || r.PostForm.Get("status") != "3" || r.PostForm.Get("amount") != "10.00" {
			t.Errorf("unexpected form %v", r.PostForm)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer srv.Close()

	res, err := newManualTestClient(srv).UpdateManualBankTransferStatus(context.Background(), "MT-1001", "3", "10.00")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	obj, ok := res.(map[string]any)
	if !ok || obj["success"] != true {
		t.Fatalf("unexpected result %+v", res)
	}
}

func TestParseManualBankTransferResponse(t *testing.T) {
	html := `<form id="f1" action="https://x/return"><input name="a" type="hidden" value="1"></form>`
	data := New("t").ParseManualBankTransferResponse(html)
	if data["form_id"] != "f1" || data["return_url"] != "https://x/return" || data["a"] != "1" {
		t.Fatalf("unexpected parse result %v", data)
	}
}
