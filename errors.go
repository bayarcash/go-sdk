package bayarcash

import (
	"encoding/json"
	"fmt"
)

// ValidationError is returned for an HTTP 422 response. Errors holds the decoded
// JSON body describing the validation failures (typically under an "error" or
// "errors" key).
type ValidationError struct {
	// Errors is the decoded JSON error body.
	Errors map[string]any
}

func (e *ValidationError) Error() string {
	return "The given data failed to pass validation."
}

// NotFoundError is returned for an HTTP 404 response.
type NotFoundError struct{}

func (e *NotFoundError) Error() string {
	return "The resource you are looking for could not be found."
}

// FailedActionError is returned for an HTTP 400 response. Message is extracted
// from the response body's "message" or "error" key, falling back to the raw
// body.
type FailedActionError struct {
	Message string
}

func (e *FailedActionError) Error() string {
	return e.Message
}

// RateLimitError is returned for an HTTP 429 response. ResetsAt holds the value
// of the x-ratelimit-reset header (a unix timestamp) when present.
type RateLimitError struct {
	ResetsAt *int64
}

func (e *RateLimitError) Error() string {
	return "Too Many Requests."
}

// APIError is returned for any other non-2xx HTTP response.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("bayarcash: API error (HTTP %d): %s", e.StatusCode, e.Body)
}

// TimeoutError is returned by Retry when the timeout elapses before the callback
// succeeds.
type TimeoutError struct {
	Output []any
}

func (e *TimeoutError) Error() string {
	return "Script timed out while waiting for the process to complete."
}

// extract400Message mirrors the PHP SDK's 400 handling: decode the body, prefer
// the "message" key then the "error" key, JSON-encoding the value if it is not a
// scalar, and falling back to the raw body.
func extract400Message(body []byte) string {
	raw := string(body)

	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return raw
	}

	m, ok := decoded.(map[string]any)
	if !ok {
		return raw
	}

	var val any
	if v, present := m["message"]; present && v != nil {
		val = v
	} else if v, present := m["error"]; present && v != nil {
		val = v
	} else {
		return raw
	}

	switch t := val.(type) {
	case string:
		return t
	default:
		if b, err := json.Marshal(val); err == nil {
			return string(b)
		}
		return fmt.Sprintf("%v", val)
	}
}
