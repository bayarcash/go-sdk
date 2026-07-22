package bayarcash

import (
	"testing"
	"time"
)

func TestBaseURISelection(t *testing.T) {
	cases := []struct {
		version string
		sandbox bool
		want    string
	}{
		{"v2", false, "https://console.bayar.cash/api/v2/"},
		{"v2", true, "https://console.bayarcash-sandbox.com/api/v2/"},
		{"v3", false, "https://api.console.bayar.cash/v3/"},
		{"v3", true, "https://api.console.bayarcash-sandbox.com/v3/"},
	}
	for _, tc := range cases {
		c := New("t", WithAPIVersion(tc.version), WithSandbox(tc.sandbox))
		if got := c.baseURI(); got != tc.want {
			t.Errorf("version=%s sandbox=%v: got %s want %s", tc.version, tc.sandbox, got, tc.want)
		}
	}
}

func TestManualTransferBaseURLSelection(t *testing.T) {
	if got := New("t").manualTransferBaseURL(); got != "https://console.bayar.cash/api" {
		t.Errorf("prod manual base url: got %s", got)
	}
	if got := New("t", WithSandbox(true)).manualTransferBaseURL(); got != "https://console.bayarcash-sandbox.com/api" {
		t.Errorf("sandbox manual base url: got %s", got)
	}
}

func TestDefaultAPIVersionAndSetter(t *testing.T) {
	c := New("t")
	if c.GetAPIVersion() != "v2" {
		t.Fatalf("default API version = %q, want v2", c.GetAPIVersion())
	}
	c.SetAPIVersion("v3")
	if c.GetAPIVersion() != "v3" {
		t.Fatalf("after SetAPIVersion: %q, want v3", c.GetAPIVersion())
	}
}

func TestTimeoutConfig(t *testing.T) {
	c := New("t")
	if c.GetTimeout() != 30*time.Second {
		t.Fatalf("default timeout = %v, want 30s", c.GetTimeout())
	}
	c.SetTimeout(60 * time.Second)
	if c.GetTimeout() != 60*time.Second {
		t.Fatalf("after SetTimeout: %v", c.GetTimeout())
	}
	if c.httpClient.Timeout != 60*time.Second {
		t.Fatalf("owned http client timeout not updated: %v", c.httpClient.Timeout)
	}
}

func TestFluentConfigChaining(t *testing.T) {
	c := New("t").UseSandbox().SetAPIVersion("v3")
	if !c.sandbox || c.GetAPIVersion() != "v3" {
		t.Fatal("fluent chaining did not apply configuration")
	}
	if c.baseURI() != "https://api.console.bayarcash-sandbox.com/v3/" {
		t.Fatalf("unexpected base URI after fluent config: %s", c.baseURI())
	}
}
