package webhook_test

import (
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/iamkanishka/increase-go/webhook"
)

// testWebhookID is the message ID used across every test in this file;
// headers doesn't take it as a parameter since it never varies.
const testWebhookID = "msg_123"

func headers(timestamp, signature string) http.Header {
	h := http.Header{}
	h.Set("webhook-id", testWebhookID)
	h.Set("webhook-timestamp", timestamp)
	h.Set("webhook-signature", signature)
	return h
}

func TestVerifySucceedsWithValidSignature(t *testing.T) {
	secret := "whsec_test_secret"
	body := []byte(`{"event":"account.created"}`)
	id := testWebhookID
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := webhook.ComputeSignature(id, ts, body, secret)

	if err := webhook.Verify(body, headers(ts, sig), secret, webhook.Options{}); err != nil {
		t.Fatalf("expected verification to succeed, got: %v", err)
	}
}

func TestVerifyFailsWithWrongSecret(t *testing.T) {
	body := []byte(`{"event":"account.created"}`)
	id := testWebhookID
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := webhook.ComputeSignature(id, ts, body, "whsec_correct")

	err := webhook.Verify(body, headers(ts, sig), "whsec_wrong", webhook.Options{})
	if !errors.Is(err, webhook.ErrSignatureMismatch) {
		t.Fatalf("expected ErrSignatureMismatch, got: %v", err)
	}
}

func TestVerifyFailsWithTamperedBody(t *testing.T) {
	secret := "whsec_test_secret"
	id := testWebhookID
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := webhook.ComputeSignature(id, ts, []byte(`{"event":"account.created"}`), secret)

	tampered := []byte(`{"event":"account.deleted"}`)
	err := webhook.Verify(tampered, headers(ts, sig), secret, webhook.Options{})
	if !errors.Is(err, webhook.ErrSignatureMismatch) {
		t.Fatalf("expected ErrSignatureMismatch for tampered body, got: %v", err)
	}
}

func TestVerifyFailsWithMissingHeaders(t *testing.T) {
	err := webhook.Verify([]byte("{}"), http.Header{}, "whsec_x", webhook.Options{})
	if !errors.Is(err, webhook.ErrMissingHeaders) {
		t.Fatalf("expected ErrMissingHeaders, got: %v", err)
	}
}

func TestVerifyFailsWithStaleTimestamp(t *testing.T) {
	secret := "whsec_test_secret"
	body := []byte(`{}`)
	id := testWebhookID
	ts := strconv.FormatInt(time.Now().Add(-1*time.Hour).Unix(), 10)
	sig := webhook.ComputeSignature(id, ts, body, secret)

	err := webhook.Verify(body, headers(ts, sig), secret, webhook.Options{Tolerance: 5 * time.Minute})
	if !errors.Is(err, webhook.ErrTimestampOutOfTolerance) {
		t.Fatalf("expected ErrTimestampOutOfTolerance, got: %v", err)
	}
}

func TestVerifyAcceptsAnyMatchingSignatureInMultiSigHeader(t *testing.T) {
	secret := "whsec_test_secret"
	body := []byte(`{}`)
	id := testWebhookID
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := webhook.ComputeSignature(id, ts, body, secret)

	multi := "v1,bogussignature== " + sig
	if err := webhook.Verify(body, headers(ts, multi), secret, webhook.Options{}); err != nil {
		t.Fatalf("expected verification to succeed with one matching signature among several, got: %v", err)
	}
}

func TestVerifyDisabledTolerance(t *testing.T) {
	secret := "whsec_test_secret"
	body := []byte(`{}`)
	id := testWebhookID
	ts := strconv.FormatInt(time.Now().Add(-72*time.Hour).Unix(), 10)
	sig := webhook.ComputeSignature(id, ts, body, secret)

	err := webhook.Verify(body, headers(ts, sig), secret, webhook.Options{Tolerance: -1})
	if err != nil {
		t.Fatalf("expected verification to succeed with tolerance disabled, got: %v", err)
	}
}
