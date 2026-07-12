// Package transport contains the default infrastructure adapter for the
// ports.Transport interface: an HTTP client that talks to the Increase
// API over the network, with automatic retries, idempotency-key
// injection for retried mutating requests, and structured logging via
// log/slog.
package transport

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/iamkanishka/increase-go/internal/infrastructure/apierror"
	"github.com/iamkanishka/increase-go/ports"
)

// Config holds everything HTTPTransport needs to make requests. It is
// assembled by the application layer from functional options; nothing
// here is exported for direct construction outside this module tree.
type Config struct {
	APIKey     string
	BaseURL    string
	HTTPClient ports.HTTPDoer
	MaxRetries int
	Logger     *slog.Logger
	Headers    map[string]string
}

// HTTPTransport is the default ports.Transport adapter, sending requests
// over the network with net/http.
type HTTPTransport struct {
	cfg Config
}

// New builds an HTTPTransport from the given configuration, filling in
// sensible defaults for anything left zero-valued.
func New(cfg Config) *HTTPTransport {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 60 * time.Second}
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.increase.com"
	}
	return &HTTPTransport{cfg: cfg}
}

var retryableStatus = map[int]bool{
	408: true, 409: true, 429: true, 500: true, 502: true, 503: true, 504: true,
}

// Do implements ports.Transport. Requests are retried automatically on
// rate limiting (429), request timeouts/conflicts (408/409), and server
// errors (500/502/503/504), honoring the Retry-After header when
// present and otherwise backing off exponentially with jitter. Because
// retries would otherwise risk duplicating a mutating request, an
// Idempotency-Key is generated (once, before the first attempt) for any
// POST/PATCH request that doesn't already carry one, so retrying can
// never double-create anything — Increase guarantees that replaying a
// request with the same key returns the original result.
func (t *HTTPTransport) Do(ctx context.Context, req ports.Request) (*ports.Response, error) {
	var bodyBytes []byte
	if req.RawBody != nil {
		bodyBytes = req.RawBody
	} else if req.Body != nil {
		b, err := json.Marshal(req.Body)
		if err != nil {
			return nil, fmt.Errorf("increase: failed to encode request body: %w", err)
		}
		bodyBytes = b
	}

	idempotencyKey := req.IdempotencyKey
	if idempotencyKey == "" && (req.Method == http.MethodPost || req.Method == http.MethodPatch) && t.cfg.MaxRetries > 0 {
		idempotencyKey = generateIdempotencyKey()
	}

	maxRetries := t.cfg.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}

	start := time.Now()
	t.cfg.Logger.DebugContext(ctx, "increase: request start", "method", req.Method, "path", req.Path)

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		resp, err := t.attempt(ctx, req, bodyBytes, idempotencyKey)
		if err == nil {
			t.cfg.Logger.DebugContext(ctx, "increase: request done", "method", req.Method, "path", req.Path,
				"status", resp.StatusCode, "duration_ms", time.Since(start).Milliseconds(), "attempts", attempt+1)
			return resp, nil
		}
		lastErr = err

		if attempt == maxRetries || !isRetryable(err) {
			break
		}
		wait := backoff(attempt, err)
		t.cfg.Logger.WarnContext(ctx, "increase: retrying request", "method", req.Method, "path", req.Path,
			"attempt", attempt+1, "wait_ms", wait.Milliseconds(), "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}

	t.cfg.Logger.ErrorContext(ctx, "increase: request failed", "method", req.Method, "path", req.Path,
		"duration_ms", time.Since(start).Milliseconds(), "error", lastErr)
	return nil, lastErr
}

func (t *HTTPTransport) attempt(ctx context.Context, req ports.Request, bodyBytes []byte, idempotencyKey string) (*ports.Response, error) {
	url := strings.TrimRight(t.cfg.BaseURL, "/") + "/" + strings.TrimLeft(req.Path, "/")

	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.Method, url, bodyReader)
	if err != nil {
		return nil, &apierror.TransportError{Err: err}
	}

	if len(req.Query) > 0 {
		httpReq.URL.RawQuery = EncodeQuery(req.Query).Encode()
	}

	httpReq.Header.Set("Authorization", "Bearer "+t.cfg.APIKey)
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", "increase-go/1.0.0")
	if req.ContentType != "" {
		httpReq.Header.Set("Content-Type", req.ContentType)
	} else if bodyBytes != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	for k, v := range t.cfg.Headers {
		httpReq.Header.Set(k, v)
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	if idempotencyKey != "" {
		httpReq.Header.Set("Idempotency-Key", idempotencyKey)
	}

	httpResp, err := t.cfg.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, &apierror.TransportError{Err: err}
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, &apierror.TransportError{Err: err}
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		apiErr := apierror.FromResponse(httpResp.StatusCode, respBody)
		if apiErr.RetryAfter == nil {
			if ra := parseRetryAfter(httpResp.Header.Get("Retry-After")); ra != nil {
				apiErr.RetryAfter = ra
			}
		}
		return nil, apiErr
	}

	return &ports.Response{
		StatusCode: httpResp.StatusCode,
		Body:       respBody,
		Header:     httpResp.Header,
	}, nil
}

func isRetryable(err error) bool {
	var apiErr *apierror.Error
	if errors.As(err, &apiErr) {
		return retryableStatus[apiErr.StatusCode]
	}
	var transportErr *apierror.TransportError
	return errors.As(err, &transportErr)
}

func backoff(attempt int, err error) time.Duration {
	var apiErr *apierror.Error
	if errors.As(err, &apiErr) && apiErr.RetryAfter != nil && *apiErr.RetryAfter >= 0 {
		return time.Duration(*apiErr.RetryAfter) * time.Second
	}
	base := math.Pow(2, float64(attempt)) * float64(200*time.Millisecond)
	jitter, _ := rand.Int(rand.Reader, big.NewInt(int64(base)/2+1))
	d := time.Duration(base) + time.Duration(jitter.Int64())
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d
}

func parseRetryAfter(v string) *int64 {
	if v == "" {
		return nil
	}
	if secs, err := strconv.ParseInt(v, 10, 64); err == nil {
		return &secs
	}
	return nil
}

// generateIdempotencyKey returns a UUID v4 string without pulling in an
// external dependency, used to make retried mutating requests safe.
func generateIdempotencyKey() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// crypto/rand.Read is documented to only fail if the system's
		// entropy source is unavailable, which practically never
		// happens; fall back to a timestamp-derived key rather than
		// silently proceeding with an all-zero buffer.
		now := time.Now().UnixNano()
		return fmt.Sprintf("increase-go-fallback-%x", now)
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16])
}
