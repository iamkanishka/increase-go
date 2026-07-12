package application

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/iamkanishka/increase-go/ports"
)

const (
	sandboxBaseURL    = "https://sandbox.increase.com"
	productionBaseURL = "https://api.increase.com"
)

// Environment selects which of Increase's environments requests are sent
// to.
type Environment string

const (
	SandboxEnvironment    Environment = "sandbox"
	ProductionEnvironment Environment = "production"
)

// config accumulates options before a Client is built. It's unexported;
// use Option values with New to configure a Client.
type config struct {
	apiKey     string
	baseURL    string
	httpClient ports.HTTPDoer
	maxRetries int
	logger     *slog.Logger
	headers    map[string]string
}

// Option configures a Client. Pass any number of these to New.
type Option func(*config)

// WithAPIKey sets the API key used to authenticate every request. If
// not provided, New falls back to the INCREASE_API_KEY environment
// variable.
func WithAPIKey(apiKey string) Option {
	return func(c *config) { c.apiKey = apiKey }
}

// WithEnvironment selects sandbox or production. Defaults to sandbox.
// WithBaseURL takes precedence if both are set.
func WithEnvironment(env Environment) Option {
	return func(c *config) {
		switch env {
		case ProductionEnvironment:
			c.baseURL = productionBaseURL
		default:
			c.baseURL = sandboxBaseURL
		}
	}
}

// WithBaseURL overrides the API base URL entirely, useful for testing
// against a local mock server. Takes precedence over WithEnvironment.
func WithBaseURL(baseURL string) Option {
	return func(c *config) { c.baseURL = baseURL }
}

// WithHTTPClient substitutes the underlying HTTP client. The provided
// client only needs to satisfy Do(*http.Request) (*http.Response, error),
// so custom RoundTrippers, instrumentation wrappers, or test doubles all
// work here.
func WithHTTPClient(client ports.HTTPDoer) Option {
	return func(c *config) { c.httpClient = client }
}

// WithMaxRetries sets how many times a request is retried after a
// retryable failure (rate limiting, server errors, or transient network
// failures) before giving up. Defaults to 2. Pass 0 to disable retries.
//
// This is safe for POST/PATCH requests specifically because the client
// automatically attaches an Idempotency-Key to any mutating request that
// doesn't already have one, generated once before the first attempt and
// reused for every retry — Increase guarantees that retrying a request
// with the same key returns the original result rather than creating a
// duplicate.
func WithMaxRetries(n int) Option {
	return func(c *config) { c.maxRetries = n }
}

// WithLogger attaches a *slog.Logger that receives structured events for
// every outgoing request: start, completion (with status and duration),
// retries, and terminal failures. By default no logging is performed.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) { c.logger = logger }
}

// WithHeader sets an additional header sent with every request. Can be
// called multiple times to set multiple headers.
func WithHeader(key, value string) Option {
	return func(c *config) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[key] = value
	}
}

func newConfig(opts ...Option) config {
	c := config{
		apiKey:     os.Getenv("INCREASE_API_KEY"),
		baseURL:    sandboxBaseURL,
		maxRetries: 2,
	}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}

// defaultHTTPDoer confirms *http.Client satisfies ports.HTTPDoer.
var _ ports.HTTPDoer = (*http.Client)(nil)
