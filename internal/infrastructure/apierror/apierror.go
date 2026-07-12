// Package apierror defines the shape of errors returned by the Increase
// API and how they're decoded from an HTTP response body.
package apierror

import (
	"encoding/json"
	"fmt"
)

// FieldError describes a single validation problem attributed to one
// request parameter, as returned in an Error's Errors slice.
type FieldError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	Pointer string `json:"pointer,omitempty"`
}

// Error represents an error returned by the Increase API itself, as
// opposed to a transport-level failure (timeout, DNS failure, and so on).
//
// Increase's error responses always carry the same top-level shape:
// type, title, status, detail, and a reason code, along with any
// field-level validation problems in Errors. See
// https://increase.com/documentation/api#errors for the full list of
// `type` and `reason` values.
type Error struct {
	Type              string       `json:"type"`
	Title             string       `json:"title"`
	Status            int          `json:"status"`
	Detail            string       `json:"detail"`
	Reason            string       `json:"reason"`
	ResourceID        string       `json:"resource_id"`
	LikelyEnvironment string       `json:"likely_environment"`
	RetryAfter        *int64       `json:"retry_after"`
	Errors            []FieldError `json:"errors"`

	// StatusCode is the HTTP status code of the response. It is always
	// populated, even if the response body couldn't be parsed into the
	// fields above (in which case Type will be "unknown_error").
	StatusCode int `json:"-"`
	// RawBody holds the raw, undecoded response body, for callers who
	// need access to fields this struct doesn't model.
	RawBody []byte `json:"-"`
}

func (e *Error) Error() string {
	base := e.Title
	if base == "" {
		base = "Increase API request failed"
	}
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s (status %d, type %s)", base, e.Detail, e.StatusCode, e.Type)
	}
	return fmt.Sprintf("%s (status %d, type %s)", base, e.StatusCode, e.Type)
}

// IsNotFound reports whether the error represents a 404 response.
func (e *Error) IsNotFound() bool { return e.StatusCode == 404 }

// IsRateLimited reports whether the error represents a 429 response.
func (e *Error) IsRateLimited() bool { return e.StatusCode == 429 }

// FromResponse decodes an API error from a non-2xx HTTP response body.
func FromResponse(statusCode int, body []byte) *Error {
	var e Error
	if len(body) > 0 && json.Unmarshal(body, &e) == nil && e.Type != "" {
		e.StatusCode = statusCode
		e.RawBody = body
		return &e
	}
	return &Error{
		Type:       "unknown_error",
		Title:      "Unexpected response shape from Increase API",
		Status:     statusCode,
		StatusCode: statusCode,
		RawBody:    body,
	}
}

// TransportError wraps a lower-level transport failure (a network error,
// a context cancellation, and so on) so it satisfies the same error
// interface conventions as Error, without pretending to be an API
// response.
type TransportError struct {
	Err error
}

func (e *TransportError) Error() string {
	return fmt.Sprintf("increase: failed to reach the API: %s", e.Err.Error())
}

func (e *TransportError) Unwrap() error { return e.Err }
