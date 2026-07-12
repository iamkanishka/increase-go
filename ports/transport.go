// Package ports defines the boundaries (hexagonal "ports") between the
// application layer of this SDK — the per-resource services in the root
// increase package, which implement Increase's business operations — and
// the infrastructure that actually moves bytes over the network.
//
// Resource services never import net/http directly. They depend only on
// the Transport interface defined here, which internal/transport's
// HTTPTransport implements as the default adapter. This keeps the domain
// and application layers free of transport concerns and makes it possible
// to substitute a different adapter (a mock, a recorder, a rate-limited
// wrapper) without touching any resource service.
package ports

import (
	"context"
	"net/http"
)

// HTTPDoer is the minimal interface a pluggable HTTP client must
// satisfy — exactly the shape of *http.Client. It's defined here,
// alongside Transport, because it's the other half of the same seam:
// Transport is the port resource services depend on; HTTPDoer is the
// port the default HTTP adapter (internal/infrastructure/transport)
// depends on, letting callers substitute a custom RoundTripper wrapper,
// instrumentation, or a test double via WithHTTPClient.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Request describes a single logical call to the Increase API, independent
// of how it is eventually transmitted.
type Request struct {
	// Method is the HTTP method, e.g. "GET", "POST", "PATCH".
	Method string
	// Path is the request path relative to the API base URL, without a
	// leading slash, e.g. "accounts" or "accounts/account_123".
	Path string
	// Body is marshaled to JSON as the request body. Nil for requests
	// without a body (GET, DELETE, and parameterless POSTs).
	Body any
	// Query holds query parameters. Nested maps are flattened into
	// dotted keys (e.g. {"created_at": {"after": x}} becomes
	// "created_at.after=x") and slices are comma-joined, matching
	// Increase's filter parameter conventions.
	Query map[string]any
	// IdempotencyKey, if non-empty, is sent as the Idempotency-Key
	// header. Callers may leave this empty for GET/DELETE requests;
	// the transport adapter is responsible for auto-generating one for
	// retried mutating requests when the caller hasn't supplied one.
	IdempotencyKey string
	// Headers holds any additional headers to send with this request,
	// layered on top of (and able to override) client-level defaults.
	Headers map[string]string
	// RawBody, when non-nil, is sent verbatim as the request body
	// instead of JSON-marshaling Body. Used for multipart/form-data
	// uploads (see the Files resource); ContentType must be set
	// alongside it.
	RawBody []byte
	// ContentType overrides the Content-Type header. Only meaningful
	// together with RawBody; JSON requests set it automatically.
	ContentType string
}

// Response is the raw result of a Transport call: a status code and the
// response body bytes, ready for the application layer to decode into a
// typed domain object.
type Response struct {
	StatusCode int
	Body       []byte
	Header     map[string][]string
}

// Transport is the port through which every resource service sends
// requests to the Increase API. Do returns a non-nil error only for
// transport-level failures (DNS, TLS, timeouts, context cancellation) or
// for HTTP responses outside the 2xx range, in which case the error will
// (when possible) unwrap to an *apierror.Error via errors.As.
type Transport interface {
	Do(ctx context.Context, req Request) (*Response, error)
}
