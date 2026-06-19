package signit

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// headerTraceIdentifier is fiskaly's per-request trace id, echoed on every
// response and invaluable when opening a support ticket.
const headerTraceIdentifier = "X-Trace-Identifier"

// APIError is a structured, non-2xx response from the fiskaly API. Every
// ergonomic method returns it (wrapped) on failure; use [AsAPIError] or
// errors.As to recover it, and the Is* helpers to branch on category.
type APIError struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// Code is fiskaly's stable, machine-readable error code (ErrorResponse.code).
	Code string
	// Title is fiskaly's short error description (ErrorResponse.error).
	Title string
	// Message is fiskaly's long, human-readable description (ErrorResponse.message).
	Message string
	// TraceID is the X-Trace-Identifier header — quote it in support requests.
	TraceID string
	// Body is the raw response body, retained for diagnostics when it did not
	// match the documented error envelope.
	Body []byte
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = e.Title
	}
	s := fmt.Sprintf("fiskaly: %d", e.StatusCode)
	if e.Code != "" {
		s += " " + e.Code
	}
	if msg != "" {
		s += ": " + msg
	}
	if e.TraceID != "" {
		s += fmt.Sprintf(" (trace %s)", e.TraceID)
	}
	return s
}

// AsAPIError recovers an *APIError from err, if one is present in its chain.
func AsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// errorEnvelope mirrors the documented fiskaly error response shape
// ({"content": {status, code, error, message}}) shared by every 4xx/5xx body.
type errorEnvelope struct {
	Content struct {
		Status  int    `json:"status"`
		Code    string `json:"code"`
		Error   string `json:"error"`
		Message string `json:"message"`
	} `json:"content"`
}

// parseAPIError builds an *APIError from a non-2xx response, decoding the
// documented error envelope when present and degrading gracefully otherwise.
func parseAPIError(statusCode int, body []byte, resp *http.Response) *APIError {
	e := &APIError{StatusCode: statusCode, Body: body}
	if resp != nil {
		e.TraceID = resp.Header.Get(headerTraceIdentifier)
	}
	var env errorEnvelope
	if len(body) > 0 && json.Unmarshal(body, &env) == nil {
		e.Code = env.Content.Code
		e.Title = env.Content.Error
		e.Message = env.Content.Message
		if env.Content.Status != 0 && e.StatusCode == 0 {
			e.StatusCode = env.Content.Status
		}
	}
	return e
}

// IsUnauthorized reports whether err is a 401 (bad or expired credentials).
func IsUnauthorized(err error) bool { return hasStatus(err, http.StatusUnauthorized) }

// IsNotFound reports whether err is a 404.
func IsNotFound(err error) bool { return hasStatus(err, http.StatusNotFound) }

// IsConflict reports whether err is a 409 (e.g. an idempotency-key conflict).
func IsConflict(err error) bool { return hasStatus(err, http.StatusConflict) }

// IsValidation reports whether err is a 400 or 422 (malformed or unprocessable
// request) — a client-side defect that retrying unchanged will not fix.
func IsValidation(err error) bool {
	return hasStatus(err, http.StatusBadRequest) || hasStatus(err, http.StatusUnprocessableEntity)
}

// IsRateLimited reports whether err is a 429.
func IsRateLimited(err error) bool { return hasStatus(err, http.StatusTooManyRequests) }

// IsServerError reports whether err is a 5xx.
func IsServerError(err error) bool {
	if apiErr, ok := AsAPIError(err); ok {
		return apiErr.StatusCode >= 500 && apiErr.StatusCode <= 599
	}
	return false
}

// IsRetryable reports whether err represents a transient condition that may
// succeed on a retry: rate limiting (429) or any server error (5xx). Mutating
// requests should be retried only with the same idempotency key.
func IsRetryable(err error) bool {
	return IsRateLimited(err) || IsServerError(err)
}

func hasStatus(err error, code int) bool {
	if apiErr, ok := AsAPIError(err); ok {
		return apiErr.StatusCode == code
	}
	return false
}

// result classifies a generated WithResponse call after the transport error has
// already been handled (so the response is non-nil). success is the typed
// JSON200 pointer; a 2xx returns it, anything else returns an *APIError built
// from the body and headers.
func result[T any](success *T, statusCode int, body []byte, httpResp *http.Response) (*T, error) {
	if statusCode >= 200 && statusCode <= 299 {
		return success, nil
	}
	return nil, parseAPIError(statusCode, body, httpResp)
}
