package bayarcash

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client is a Bayarcash API client. Create one with New. A Client is safe for
// use by multiple goroutines only if you do not mutate its configuration (via
// the Set* / UseSandbox methods) after construction; configure it once, up
// front, as the PHP SDK does.
type Client struct {
	token      string
	secretKey  string
	sandbox    bool
	apiVersion string
	timeout    time.Duration

	httpClient    *http.Client
	ownHTTPClient bool

	// Test / advanced overrides for the base URIs. Empty means "use the
	// standard host for the current environment and API version".
	baseURLOverride       string
	manualBaseURLOverride string
}

// Option configures a Client during construction.
type Option func(*Client)

// WithSecretKey sets the API secret key used to sign requests and verify
// callbacks. The per-call secretKey argument on the checksum/verify methods
// takes precedence; this value is used when that argument is empty.
func WithSecretKey(secretKey string) Option {
	return func(c *Client) { c.secretKey = secretKey }
}

// WithSandbox selects the sandbox environment when sandbox is true.
func WithSandbox(sandbox bool) Option {
	return func(c *Client) { c.sandbox = sandbox }
}

// WithAPIVersion sets the API version, "v2" (default) or "v3".
func WithAPIVersion(version string) Option {
	return func(c *Client) { c.apiVersion = version }
}

// WithTimeout sets the request timeout. The default is 30 seconds.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

// WithHTTPClient sets a custom *http.Client. When provided, its Timeout is left
// untouched by WithTimeout / SetTimeout.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithBaseURL overrides the API base URL (must end with a trailing slash). This
// is primarily useful for testing or self-hosted gateways; leave it unset to use
// the standard Bayarcash hosts.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURLOverride = baseURL }
}

// New creates a Bayarcash client authenticated with the given API token.
func New(token string, opts ...Option) *Client {
	c := &Client{
		token:      token,
		apiVersion: "v2",
		timeout:    30 * time.Second,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: c.timeout}
		c.ownHTTPClient = true
	}
	return c
}

// SetToken updates the API token. Returns the client for chaining.
func (c *Client) SetToken(token string) *Client {
	c.token = token
	return c
}

// SetSecretKey updates the API secret key. Returns the client for chaining.
func (c *Client) SetSecretKey(secretKey string) *Client {
	c.secretKey = secretKey
	return c
}

// UseSandbox switches the client to the sandbox environment. Returns the client
// for chaining.
func (c *Client) UseSandbox() *Client {
	c.sandbox = true
	return c
}

// SetAPIVersion sets the API version ("v2" or "v3"). Returns the client for
// chaining.
func (c *Client) SetAPIVersion(version string) *Client {
	c.apiVersion = version
	return c
}

// GetAPIVersion returns the API version currently in use.
func (c *Client) GetAPIVersion() string {
	return c.apiVersion
}

// SetTimeout sets the request timeout. Returns the client for chaining.
func (c *Client) SetTimeout(d time.Duration) *Client {
	c.timeout = d
	if c.ownHTTPClient {
		c.httpClient.Timeout = d
	}
	return c
}

// GetTimeout returns the request timeout.
func (c *Client) GetTimeout() time.Duration {
	return c.timeout
}

// resolveSecret returns secretKey when non-empty, otherwise the client's
// configured secret key.
func (c *Client) resolveSecret(secretKey string) string {
	if secretKey != "" {
		return secretKey
	}
	return c.secretKey
}

// baseURI returns the API base URI for the current environment and API version.
func (c *Client) baseURI() string {
	if c.baseURLOverride != "" {
		return c.baseURLOverride
	}
	if c.apiVersion == "v3" {
		if c.sandbox {
			return "https://api.console.bayarcash-sandbox.com/v3/"
		}
		return "https://api.console.bayar.cash/v3/"
	}
	if c.sandbox {
		return "https://console.bayarcash-sandbox.com/api/v2/"
	}
	return "https://console.bayar.cash/api/v2/"
}

// manualTransferBaseURL returns the base URL for the manual bank transfer
// endpoints (which live outside the versioned API).
func (c *Client) manualTransferBaseURL() string {
	if c.manualBaseURLOverride != "" {
		return c.manualBaseURLOverride
	}
	if c.sandbox {
		return "https://console.bayarcash-sandbox.com/api"
	}
	return "https://console.bayar.cash/api"
}

// request performs an HTTP request against the API base URI and returns the raw
// response body, mapping non-2xx responses to typed errors.
func (c *Client) request(ctx context.Context, method, uri string, body io.Reader, contentType string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURI()+uri, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, mapError(resp, respBody)
	}
	return respBody, nil
}

func (c *Client) get(ctx context.Context, uri string) ([]byte, error) {
	return c.request(ctx, http.MethodGet, uri, nil, "")
}

func (c *Client) postForm(ctx context.Context, uri string, values url.Values) ([]byte, error) {
	return c.formRequest(ctx, http.MethodPost, uri, values)
}

func (c *Client) putForm(ctx context.Context, uri string, values url.Values) ([]byte, error) {
	return c.formRequest(ctx, http.MethodPut, uri, values)
}

func (c *Client) deleteForm(ctx context.Context, uri string, values url.Values) ([]byte, error) {
	return c.formRequest(ctx, http.MethodDelete, uri, values)
}

func (c *Client) formRequest(ctx context.Context, method, uri string, values url.Values) ([]byte, error) {
	var body io.Reader
	contentType := ""
	if len(values) > 0 {
		body = strings.NewReader(values.Encode())
		contentType = "application/x-www-form-urlencoded"
	}
	return c.request(ctx, method, uri, body, contentType)
}

// mapError converts a non-2xx response into the appropriate typed error.
func mapError(resp *http.Response, body []byte) error {
	switch resp.StatusCode {
	case http.StatusUnprocessableEntity: // 422
		var m map[string]any
		_ = json.Unmarshal(body, &m)
		return &ValidationError{Errors: m}
	case http.StatusNotFound: // 404
		return &NotFoundError{}
	case http.StatusBadRequest: // 400
		return &FailedActionError{Message: extract400Message(body)}
	case http.StatusTooManyRequests: // 429
		var resetsAt *int64
		if h := resp.Header.Get("x-ratelimit-reset"); h != "" {
			if n, err := strconv.ParseInt(h, 10, 64); err == nil {
				resetsAt = &n
			}
		}
		return &RateLimitError{ResetsAt: resetsAt}
	default:
		return &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}
}
