package bayarcash

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ManualBankTransferResult is the outcome of CreateManualBankTransfer. The
// gateway may respond in several shapes; inspect the fields to determine which:
//   - Success/HTMLForm/FormData/ReturnURL when it returns an HTML form,
//   - JSON when it returns a JSON body,
//   - Raw when it returns a non-JSON, non-form body,
//   - IsRedirect/RedirectURL/Location when a redirect was returned but not
//     followed (allowRedirect was false).
type ManualBankTransferResult struct {
	StatusCode  int
	Success     bool
	HTMLForm    string
	FormData    map[string]string
	ReturnURL   string
	IsRedirect  bool
	RedirectURL string
	Location    string
	JSON        any
	Raw         string
}

var (
	mbtFormIDRegex = regexp.MustCompile(`id="([^"]+)"`)
	mbtActionRegex = regexp.MustCompile(`action="([^"]+)"`)
	mbtInputRegex  = regexp.MustCompile(`<input name="([^"]+)" type="hidden" value="([^"]*)">`)
)

var manualTransferContentTypes = map[string]string{
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"png":  "image/png",
	"gif":  "image/gif",
	"pdf":  "application/pdf",
}

// CreateManualBankTransfer submits a manual (offline) bank transfer, optionally
// with a proof-of-payment file (jpeg/png/gif/pdf). When allowRedirect is false,
// HTTP redirects are not followed and are reported via the result's IsRedirect /
// RedirectURL fields.
func (c *Client) CreateManualBankTransfer(ctx context.Context, req ManualBankTransferRequest, allowRedirect bool) (*ManualBankTransferResult, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}

	if req.BankTransferDate == "" {
		req.BankTransferDate = time.Now().Format("2006-01-02")
	}

	body, contentType, err := req.multipartBody()
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.manualTransferBaseURL()+"/manual-bank-transfer", body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.token)
	httpReq.Header.Set("Content-Type", contentType)

	resp, err := c.manualHTTPClient(allowRedirect).Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return processManualTransferResponse(string(respBody), resp.StatusCode, resp.Header.Get("Location"), allowRedirect)
}

// UpdateManualBankTransferStatus updates the status of an existing manual bank
// transfer, identified by its reference number. It returns the decoded response
// (a map, slice, scalar, or raw string depending on the gateway).
func (c *Client) UpdateManualBankTransferStatus(ctx context.Context, refNo, status, amount string) (any, error) {
	form := url.Values{}
	form.Set("ref_no", refNo)
	form.Set("status", status)
	form.Set("amount", amount)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.manualTransferBaseURL()+"/manual-bank-transfer/update-status", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.token)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.manualHTTPClient(true).Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return handleManualAPIResponse(string(respBody), resp.StatusCode)
}

// ParseManualBankTransferResponse extracts structured data (form id, return url,
// and hidden inputs) from an HTML form response.
func (c *Client) ParseManualBankTransferResponse(htmlResponse string) map[string]string {
	return parseManualBankTransferResponse(htmlResponse)
}

// manualHTTPClient returns an *http.Client for the manual-transfer endpoints,
// preserving the configured transport/timeout but controlling redirect
// following.
func (c *Client) manualHTTPClient(allowRedirect bool) *http.Client {
	mc := &http.Client{
		Transport: c.httpClient.Transport,
		Timeout:   c.httpClient.Timeout,
	}
	if !allowRedirect {
		mc.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	return mc
}

func (r ManualBankTransferRequest) validate() error {
	checks := []struct {
		name    string
		missing bool
	}{
		{"portal_key", r.PortalKey == ""},
		{"buyer_name", r.BuyerName == ""},
		{"buyer_email", r.BuyerEmail == ""},
		{"order_amount", r.OrderAmount == ""},
		{"order_no", r.OrderNo == ""},
		{"payment_gateway", r.PaymentGateway == 0},
		{"merchant_bank_name", r.MerchantBankName == ""},
		{"merchant_bank_account", r.MerchantBankAccount == ""},
		{"merchant_bank_account_holder", r.MerchantBankAccountHolder == ""},
		{"bank_transfer_type", r.BankTransferType == ""},
		{"bank_transfer_notes", r.BankTransferNotes == ""},
	}
	for _, chk := range checks {
		if chk.missing {
			return fmt.Errorf("Required field '%s' is missing", chk.name)
		}
	}
	if r.PaymentGateway != 2 {
		return errors.New("Invalid payment gateway. Value must be 2 for manual bank transfers.")
	}
	if r.ProofOfPayment != "" {
		if _, err := os.Stat(r.ProofOfPayment); err != nil {
			return errors.New("Proof of payment file does not exist")
		}
	}
	return nil
}

// fields returns the non-file form fields, in a stable order.
func (r ManualBankTransferRequest) fields() [][2]string {
	fields := [][2]string{
		{"portal_key", r.PortalKey},
		{"payment_gateway", strconv.Itoa(r.PaymentGateway)},
		{"order_no", r.OrderNo},
		{"order_amount", r.OrderAmount},
		{"buyer_name", r.BuyerName},
		{"buyer_email", r.BuyerEmail},
		{"merchant_bank_name", r.MerchantBankName},
		{"merchant_bank_account", r.MerchantBankAccount},
		{"merchant_bank_account_holder", r.MerchantBankAccountHolder},
		{"bank_transfer_type", r.BankTransferType},
		{"bank_transfer_notes", r.BankTransferNotes},
		{"bank_transfer_date", r.BankTransferDate},
	}
	if r.BuyerTelNo != "" {
		fields = append(fields, [2]string{"buyer_tel_no", r.BuyerTelNo})
	}
	for k, v := range r.Extra {
		fields = append(fields, [2]string{k, v})
	}
	return fields
}

// multipartBody builds the multipart/form-data request body, attaching the
// proof-of-payment file when present.
func (r ManualBankTransferRequest) multipartBody() (io.Reader, string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	for _, f := range r.fields() {
		if f[1] == "" {
			continue
		}
		if err := writer.WriteField(f[0], f[1]); err != nil {
			return nil, "", err
		}
	}

	if r.ProofOfPayment != "" {
		if _, err := os.Stat(r.ProofOfPayment); err == nil {
			if err := writeProofOfPayment(writer, r.ProofOfPayment); err != nil {
				return nil, "", err
			}
		}
	}

	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return &buf, writer.FormDataContentType(), nil
}

func writeProofOfPayment(writer *multipart.Writer, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	header := make(map[string][]string)
	header["Content-Disposition"] = []string{
		fmt.Sprintf(`form-data; name="proof_of_payment"; filename="%s"`, filepath.Base(path)),
	}
	header["Content-Type"] = []string{manualTransferFileContentType(path)}

	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(part, file)
	return err
}

func manualTransferFileContentType(path string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	if ct, ok := manualTransferContentTypes[ext]; ok {
		return ct
	}
	return "application/octet-stream"
}

func processManualTransferResponse(body string, statusCode int, location string, allowRedirect bool) (*ManualBankTransferResult, error) {
	if statusCode >= 200 && statusCode < 300 {
		if strings.Contains(body, "<form") {
			parsed := parseManualBankTransferResponse(body)
			return &ManualBankTransferResult{
				StatusCode: statusCode,
				Success:    true,
				HTMLForm:   body,
				FormData:   parsed,
				ReturnURL:  parsed["return_url"],
			}, nil
		}
		if decoded, ok := tryDecodeTruthyJSON(body); ok {
			return &ManualBankTransferResult{StatusCode: statusCode, JSON: decoded}, nil
		}
		return &ManualBankTransferResult{StatusCode: statusCode, Raw: body}, nil
	}

	if statusCode >= 300 && statusCode < 400 && !allowRedirect {
		return &ManualBankTransferResult{
			StatusCode:  statusCode,
			IsRedirect:  true,
			RedirectURL: body,
			Location:    location,
		}, nil
	}

	return nil, manualAPIError(body, statusCode)
}

func handleManualAPIResponse(body string, statusCode int) (any, error) {
	if statusCode >= 200 && statusCode < 300 {
		if decoded, ok := tryDecodeTruthyJSON(body); ok {
			return decoded, nil
		}
		return body, nil
	}
	return nil, manualAPIError(body, statusCode)
}

func manualAPIError(body string, statusCode int) error {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(body), &decoded); err == nil {
		if msg, ok := decoded["message"]; ok && msg != nil {
			return fmt.Errorf("%v", msg)
		}
	}
	trimmed := body
	if len(trimmed) > 200 {
		trimmed = trimmed[:200]
	}
	return fmt.Errorf("API Error (HTTP %d): %s", statusCode, trimmed)
}

// tryDecodeTruthyJSON decodes body as JSON and reports whether the result is
// "truthy" in the PHP sense (mirroring `if ($x = json_decode($body))`).
func tryDecodeTruthyJSON(body string) (any, bool) {
	if strings.TrimSpace(body) == "" {
		return nil, false
	}
	var v any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		return nil, false
	}
	if !isTruthy(v) {
		return nil, false
	}
	return v, true
}

func isTruthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t != ""
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	default:
		return true
	}
}

func parseManualBankTransferResponse(htmlResponse string) map[string]string {
	data := map[string]string{}

	if m := mbtFormIDRegex.FindStringSubmatch(htmlResponse); m != nil {
		data["form_id"] = m[1]
	}
	if m := mbtActionRegex.FindStringSubmatch(htmlResponse); m != nil {
		data["return_url"] = m[1]
	}
	for _, m := range mbtInputRegex.FindAllStringSubmatch(htmlResponse, -1) {
		data[m[1]] = m[2]
	}
	return data
}
