// Package webhook verifies the authenticity of incoming webhook requests
// from Increase.
//
// Increase signs every webhook using the Standard Webhooks specification
// (https://www.standardwebhooks.com/): each request carries
// "webhook-id", "webhook-timestamp", and "webhook-signature" headers, and
// the signature is an HMAC-SHA256 of "{id}.{timestamp}.{raw_body}" using
// your endpoint's signing secret, base64-encoded and prefixed with "v1,".
// See https://increase.com/documentation/webhooks#securing-your-webhook-endpoint
// for the full specification.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultTolerance is the maximum allowed age, in either direction,
// between a webhook's timestamp and now, matching Increase's own
// recommendation.
const DefaultTolerance = 5 * time.Minute

var (
	// ErrMissingHeaders is returned when one or more of the required
	// webhook-id, webhook-timestamp, or webhook-signature headers are
	// absent.
	ErrMissingHeaders = errors.New("increase/webhook: missing webhook-id, webhook-timestamp, or webhook-signature header")
	// ErrInvalidTimestamp is returned when the webhook-timestamp header
	// isn't a valid integer.
	ErrInvalidTimestamp = errors.New("increase/webhook: invalid webhook-timestamp header")
	// ErrTimestampOutOfTolerance is returned when the webhook's
	// timestamp is further from the current time than the configured
	// tolerance allows, which helps guard against replay attacks.
	ErrTimestampOutOfTolerance = errors.New("increase/webhook: timestamp outside of allowed tolerance")
	// ErrSignatureMismatch is returned when none of the signatures in
	// the webhook-signature header match the expected value — most
	// likely because the signing secret is wrong, or the body was
	// altered or re-encoded before verification.
	ErrSignatureMismatch = errors.New("increase/webhook: signature mismatch")
)

// Options configures signature verification.
type Options struct {
	// Tolerance is the maximum allowed age (in either direction)
	// between the webhook's timestamp and now. Zero uses
	// DefaultTolerance. Set to a negative value to disable timestamp
	// checking entirely (not recommended).
	Tolerance time.Duration
}

// Verify checks a webhook request's signature and timestamp, given the
// exact raw request body bytes Increase sent (not a body that has
// already been decoded and re-encoded — the signature covers the literal
// bytes received), the request headers, and your endpoint's signing
// secret from the Increase dashboard.
//
// Call this as early as possible in your webhook handler, before doing
// anything else with the payload:
//
//	body, _ := io.ReadAll(r.Body)
//	if err := webhook.Verify(body, r.Header, signingSecret, webhook.Options{}); err != nil {
//		http.Error(w, "invalid signature", http.StatusBadRequest)
//		return
//	}
//	var event map[string]any
//	json.Unmarshal(body, &event)
func Verify(rawBody []byte, headers http.Header, signingSecret string, opts Options) error {
	id := headers.Get("webhook-id")
	timestamp := headers.Get("webhook-timestamp")
	signatureHeader := headers.Get("webhook-signature")
	if id == "" || timestamp == "" || signatureHeader == "" {
		return ErrMissingHeaders
	}

	tolerance := opts.Tolerance
	if tolerance == 0 {
		tolerance = DefaultTolerance
	}
	if tolerance > 0 {
		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil {
			return ErrInvalidTimestamp
		}
		age := time.Since(time.Unix(ts, 0))
		if age < 0 {
			age = -age
		}
		if age > tolerance {
			return ErrTimestampOutOfTolerance
		}
	}

	expected := ComputeSignature(id, timestamp, rawBody, signingSecret)
	for _, candidate := range strings.Fields(signatureHeader) {
		if constantTimeEqual(candidate, expected) {
			return nil
		}
	}
	return ErrSignatureMismatch
}

// ComputeSignature computes the expected "v1,<base64>" signature for a
// webhook payload, the same way Increase does. It's exposed mainly for
// testing your own webhook handler against fixtures — Verify is what you
// want for actually verifying incoming requests.
func ComputeSignature(id, timestamp string, rawBody []byte, signingSecret string) string {
	signedPayload := fmt.Sprintf("%s.%s.%s", id, timestamp, rawBody)
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(signedPayload))
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// constantTimeEqual compares two strings in constant time with respect
// to their contents, to avoid leaking timing information that could aid
// an attacker in forging a signature.
func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
