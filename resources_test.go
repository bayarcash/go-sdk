package bayarcash

import (
	"encoding/json"
	"testing"
)

func TestFlexStringTolerantDecoding(t *testing.T) {
	var pi PaymentIntent
	// amount as a JSON number, id as a string, status as a number.
	if err := json.Unmarshal([]byte(`{"id":"pi_1","amount":10.5,"status":3}`), &pi); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if pi.ID == nil || pi.ID.String() != "pi_1" {
		t.Fatalf("id = %v", pi.ID)
	}
	if pi.Amount == nil || pi.Amount.String() != "10.5" {
		t.Fatalf("amount = %v", pi.Amount)
	}
	f, err := pi.Amount.Float64()
	if err != nil || f != 10.5 {
		t.Fatalf("amount float = %v (%v)", f, err)
	}
	if pi.Status == nil || pi.Status.String() != "3" {
		t.Fatalf("status = %v", pi.Status)
	}
}

func TestFlexStringFromQuotedNumber(t *testing.T) {
	var tx Transaction
	if err := json.Unmarshal([]byte(`{"amount":"10.00","status":"3"}`), &tx); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if tx.Amount.String() != "10.00" || tx.Status.String() != "3" {
		t.Fatalf("unexpected values amount=%v status=%v", tx.Amount, tx.Status)
	}
}

func TestOmittedFieldsAreNil(t *testing.T) {
	var pi PaymentIntent
	if err := json.Unmarshal([]byte(`{"order_number":"ORD1"}`), &pi); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if pi.OrderNumber == nil || *pi.OrderNumber != "ORD1" {
		t.Fatalf("order_number = %v", pi.OrderNumber)
	}
	if pi.URL != nil || pi.Amount != nil || pi.Status != nil {
		t.Fatal("omitted fields should decode to nil")
	}
}

func TestUnknownFieldsIgnored(t *testing.T) {
	var p Portal
	if err := json.Unmarshal([]byte(`{"portal_key":"pk","brand_new_field_from_api":"value"}`), &p); err != nil {
		t.Fatalf("unmarshal with unknown field failed: %v", err)
	}
	if p.PortalKey == nil || *p.PortalKey != "pk" {
		t.Fatalf("portal_key = %v", p.PortalKey)
	}
}

func TestFlexBoolTolerantDecoding(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{`true`, true},
		{`false`, false},
		{`1`, true},
		{`0`, false},
		{`"1"`, true},
		{`"true"`, true},
	}
	for _, tc := range cases {
		var b FlexBool
		if err := json.Unmarshal([]byte(tc.in), &b); err != nil {
			t.Fatalf("unmarshal %s: %v", tc.in, err)
		}
		if b.Bool() != tc.want {
			t.Errorf("FlexBool(%s) = %v, want %v", tc.in, b.Bool(), tc.want)
		}
	}
}

func TestTransactionNestedObjectsDecode(t *testing.T) {
	body := `{"id":"trx_1","metadata":{"invoice":"INV-1"},"payment_gateway":{"id":1,"name":"FPX"}}`
	var tx Transaction
	if err := json.Unmarshal([]byte(body), &tx); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if tx.Metadata["invoice"] != "INV-1" {
		t.Fatalf("metadata = %v", tx.Metadata)
	}
	if tx.PaymentGateway["name"] != "FPX" {
		t.Fatalf("payment_gateway = %v", tx.PaymentGateway)
	}
}

func TestStatusHelpers(t *testing.T) {
	if FpxStatusText(FpxStatusSuccess) != "Successful" {
		t.Errorf("FpxStatusText(success) = %q", FpxStatusText(FpxStatusSuccess))
	}
	if FpxStatusText(99) != "UNKNOWN STATUS" {
		t.Errorf("FpxStatusText(99) = %q", FpxStatusText(99))
	}
	if DirectDebitStatusText(DirectDebitStatusActive) != "Active" {
		t.Errorf("DirectDebitStatusText(active) = %q", DirectDebitStatusText(DirectDebitStatusActive))
	}
	if DobwStatusText(DobwStatusCancelled) != "Cancelled" {
		t.Errorf("DobwStatusText(cancelled) = %q", DobwStatusText(DobwStatusCancelled))
	}
	if DirectDebitApplicationTypeText(ApplicationTypeEnrolment) != "Enrollment" {
		t.Errorf("application type text mismatch")
	}
	if DirectDebitFrequencyModeText(FrequencyModeMonthly) != "Monthly" {
		t.Errorf("frequency mode text mismatch")
	}
}

func TestPaymentChannelConstants(t *testing.T) {
	// Verify the gap: no id 20, ShopeePay = 21.
	if ShopeePay != 21 {
		t.Errorf("ShopeePay = %d, want 21", ShopeePay)
	}
	if GrabPL != 19 {
		t.Errorf("GrabPL = %d, want 19", GrabPL)
	}
	if FPX != 1 || ManualTransfer != 2 || FpxDirectDebit != 3 {
		t.Error("core channel constants incorrect")
	}
}
