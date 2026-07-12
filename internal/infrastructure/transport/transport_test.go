package transport_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/iamkanishka/increase-go/internal/infrastructure/apierror"
	"github.com/iamkanishka/increase-go/internal/infrastructure/transport"
	"github.com/iamkanishka/increase-go/ports"
)

func TestDoSuccessReturnsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Authorization"), "Bearer sk_test"; got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"acc_1"}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL})
	resp, err := tr.Do(context.Background(), ports.Request{Method: "GET", Path: "accounts/acc_1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var out struct{ ID string }
	if err := json.Unmarshal(resp.Body, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out.ID != "acc_1" {
		t.Fatalf("got %q, want acc_1", out.ID)
	}
}

func TestDoRetriesOnServerErrorThenSucceeds(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"type":"internal_server_error","title":"boom","status":500}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL, MaxRetries: 3})
	resp, err := tr.Do(context.Background(), ports.Request{Method: "GET", Path: "accounts"})
	if err != nil {
		t.Fatalf("expected eventual success, got error: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
	if string(resp.Body) != `{"ok":true}` {
		t.Fatalf("unexpected body: %s", resp.Body)
	}
}

func TestDoGivesUpAfterMaxRetries(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"type":"server_error","title":"down","status":503}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL, MaxRetries: 2})
	_, err := tr.Do(context.Background(), ports.Request{Method: "GET", Path: "accounts"})
	if err == nil {
		t.Fatal("expected an error after exhausting retries")
	}
	if attempts != 3 { // 1 initial + 2 retries
		t.Fatalf("expected 3 total attempts, got %d", attempts)
	}
	var apiErr *apierror.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *apierror.Error, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 503 {
		t.Fatalf("expected status 503, got %d", apiErr.StatusCode)
	}
}

func TestDoDoesNotRetryOnClientError(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"type":"invalid_request_error","title":"bad","status":422,"detail":"missing field"}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL, MaxRetries: 3})
	_, err := tr.Do(context.Background(), ports.Request{Method: "POST", Path: "accounts"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if attempts != 1 {
		t.Fatalf("expected exactly 1 attempt for a non-retryable error, got %d", attempts)
	}
}

func TestDoGeneratesStableIdempotencyKeyAcrossRetries(t *testing.T) {
	var keys []string
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		if atomic.AddInt32(&attempts, 1) < 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"type":"rate_limited_error","title":"slow down","status":429,"retry_after":0}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL, MaxRetries: 2})
	_, err := tr.Do(context.Background(), ports.Request{Method: "POST", Path: "accounts", Body: map[string]string{"name": "test"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(keys) != 2 {
		t.Fatalf("expected 2 attempts, got %d", len(keys))
	}
	if keys[0] == "" || keys[0] != keys[1] {
		t.Fatalf("expected the same non-empty idempotency key across retries, got %v", keys)
	}
}

func TestDoRespectsCallerSuppliedIdempotencyKey(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Idempotency-Key")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL})
	_, err := tr.Do(context.Background(), ports.Request{Method: "POST", Path: "accounts", IdempotencyKey: "my-custom-key"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "my-custom-key" {
		t.Fatalf("got idempotency key %q, want %q", got, "my-custom-key")
	}
}

func TestDoEncodesNestedQueryParams(t *testing.T) {
	var rawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[],"next_cursor":""}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL})
	_, err := tr.Do(context.Background(), ports.Request{
		Method: "GET",
		Path:   "accounts",
		Query: map[string]any{
			"created_at": map[string]any{"after": "2024-01-01"},
			"limit":      float64(10),
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rawQuery == "" {
		t.Fatal("expected a non-empty query string")
	}
}

func TestDoContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	tr := transport.New(transport.Config{APIKey: "sk_test", BaseURL: srv.URL})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := tr.Do(ctx, ports.Request{Method: "GET", Path: "accounts"})
	if err == nil {
		t.Fatal("expected an error for a cancelled context")
	}
}
