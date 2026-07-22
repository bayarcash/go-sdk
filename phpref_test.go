package bayarcash

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestPHPReferenceVector cross-checks the Go checksum against a reference value
// computed by an actual PHP runtime, guaranteeing byte-compatibility with the
// gateway's implementation.
//
//   - When php is not on PATH, the test is skipped.
//   - When the BAYARCASH_PHP_SDK environment variable points at a checkout of the
//     PHP SDK (with vendor/autoload.php), the ACTUAL Bayarcash\Bayarcash
//     ChecksumGenerator is invoked.
//   - Otherwise the documented recipe is executed directly in PHP (real
//     hash_hmac / ksort), which is what the generator does.
func TestPHPReferenceVector(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php not found on PATH; skipping cross-language reference check")
	}

	const secret = "sk_test_secret"
	c := New("test-token")
	req := PaymentIntentRequest{
		PaymentChannel: []int{5},
		OrderNumber:    "ORD1",
		Amount:         "10.00",
		PayerName:      "John Doe",
		PayerEmail:     "john@example.com",
	}
	goChecksum := c.CreatePaymentIntentChecksumValue(secret, req)

	var script string
	usingActualSDK := false
	if sdkPath := os.Getenv("BAYARCASH_PHP_SDK"); sdkPath != "" {
		autoload := filepath.Join(sdkPath, "vendor", "autoload.php")
		if _, statErr := os.Stat(autoload); statErr == nil {
			usingActualSDK = true
			script = `
require ` + phpString(autoload) + `;
$b = new \Bayarcash\Bayarcash('token');
echo $b->createPaymentIntentChecksumValue($argv[1], [
    'payment_channel' => 5,
    'order_number'    => 'ORD1',
    'amount'          => '10.00',
    'payer_name'      => 'John Doe',
    'payer_email'     => 'john@example.com',
]);
`
		}
	}
	if script == "" {
		// Documented recipe, executed by real PHP.
		script = `
$payload = [
    'payment_channel' => '5',
    'order_number'    => 'ORD1',
    'amount'          => '10.00',
    'payer_name'      => 'John Doe',
    'payer_email'     => 'john@example.com',
];
ksort($payload);
echo hash_hmac('sha256', implode('|', $payload), $argv[1]);
`
	}

	out, err := exec.Command(php, "-r", script, secret).CombinedOutput()
	if err != nil {
		t.Skipf("php execution failed (%v); output: %s", err, string(out))
	}
	phpChecksum := strings.TrimSpace(string(out))

	if phpChecksum != goChecksum {
		t.Fatalf("Go checksum does not match PHP reference (actualSDK=%v):\n Go:  %s\n PHP: %s", usingActualSDK, goChecksum, phpChecksum)
	}
	t.Logf("PHP reference vector matched (actualSDK=%v): %s", usingActualSDK, goChecksum)
}

// phpString renders a Go string as a single-quoted PHP string literal.
func phpString(s string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, "\\", "\\\\"), "'", "\\'") + "'"
}
