// Package increase is an independent, hexagonal/DDD-architecture Go
// client for the Increase API (https://increase.com) — banking-as-a-
// service for accounts, ACH/wire/check/RTP/FedNow transfers, cards,
// entities, and more.
//
//	client := increase.New(increase.WithAPIKey("sandbox_..."))
//	account, err := client.Accounts.Get(ctx, "account_in71c4amph0vgo2qllky")
//
// # Architecture
//
// This file is the only one in the root directory. Everything it
// exports is implemented in layered subpackages, following domain-driven
// design:
//
//	domain/                 Entities, value objects, enums, and
//	                        request/response types for every resource.
//	                        Pure data — no behavior, no HTTP awareness.
//	ports/                  The hexagonal boundary: Transport is the one
//	                        interface every resource service depends on;
//	                        HTTPDoer is the seam the default HTTP adapter
//	                        depends on.
//	application/            The use-case layer: Client and one *XService
//	                        per resource (AccountService, CardService,
//	                        ...), each a thin wrapper over ports.Transport.
//	internal/infrastructure/transport/  The default ports.Transport
//	                        adapter: net/http with automatic retries,
//	                        idempotency-key injection, and structured
//	                        log/slog logging.
//	internal/infrastructure/apierror/   Decodes Increase's API error
//	                        response shape.
//	pagination/             Generic, lazy cursor pagination (Page[T],
//	                        Iterator[T]), used by every List method.
//	webhook/                Standard Webhooks signature verification.
//
// Resource services and domain types never import net/http directly;
// they depend only on ports.Transport, so the default adapter can be
// swapped out (for testing, instrumentation, or a different transport
// entirely) without touching any business logic.
//
// This package (increase) is a thin, stable facade over application: it
// re-exports Client, New, every functional option, and the error types
// and helpers, so callers only ever need to import
// "github.com/iamkanishka/increase-go" and "github.com/iamkanishka/increase-go/domain"
// regardless of how the implementation beneath is organized.
package increase

import (
	"log/slog"

	"github.com/iamkanishka/increase-go/application"
	"github.com/iamkanishka/increase-go/ports"
)

// Client is the entry point for the Increase API. Construct one with
// New. Every resource is a field on Client, grouped the same way
// Increase's API documentation groups them — client.Accounts,
// client.ACHTransfers, client.Cards, and so on — plus
// client.Simulations for the sandbox-only simulation endpoints.
type Client = application.Client

// New builds a Client. With no options, it reads INCREASE_API_KEY from
// the environment and talks to the sandbox environment.
//
//	client := increase.New(
//		increase.WithAPIKey(os.Getenv("INCREASE_API_KEY")),
//		increase.WithEnvironment(increase.ProductionEnvironment),
//	)
func New(opts ...Option) *Client {
	return application.New(opts...)
}

// Option configures a Client. Pass any number of these to New.
type Option = application.Option

// Environment selects which of Increase's environments requests are
// sent to.
type Environment = application.Environment

const (
	SandboxEnvironment    = application.SandboxEnvironment
	ProductionEnvironment = application.ProductionEnvironment
)

// WithAPIKey sets the API key used to authenticate every request. If
// not provided, New falls back to the INCREASE_API_KEY environment
// variable.
func WithAPIKey(apiKey string) Option { return application.WithAPIKey(apiKey) }

// WithEnvironment selects sandbox or production. Defaults to sandbox.
// WithBaseURL takes precedence if both are set.
func WithEnvironment(env Environment) Option { return application.WithEnvironment(env) }

// WithBaseURL overrides the API base URL entirely, useful for testing
// against a local mock server. Takes precedence over WithEnvironment.
func WithBaseURL(baseURL string) Option { return application.WithBaseURL(baseURL) }

// WithHTTPClient substitutes the underlying HTTP client. The provided
// client only needs to satisfy Do(*http.Request) (*http.Response, error)
// — see ports.HTTPDoer — so custom RoundTrippers, instrumentation
// wrappers, or test doubles all work here.
func WithHTTPClient(client ports.HTTPDoer) Option { return application.WithHTTPClient(client) }

// WithMaxRetries sets how many times a request is retried after a
// retryable failure (rate limiting, server errors, or transient network
// failures) before giving up. Defaults to 2. Pass 0 to disable retries.
//
// This is safe for POST/PATCH requests specifically because the client
// automatically attaches an Idempotency-Key to any mutating request
// that doesn't already have one, generated once before the first
// attempt and reused for every retry — Increase guarantees that
// retrying a request with the same key returns the original result
// rather than creating a duplicate.
func WithMaxRetries(n int) Option { return application.WithMaxRetries(n) }

// WithLogger attaches a *slog.Logger that receives structured events
// for every outgoing request: start, completion (with status and
// duration), retries, and terminal failures. By default no logging is
// performed.
func WithLogger(logger *slog.Logger) Option { return application.WithLogger(logger) }

// WithHeader sets an additional header sent with every request. Can be
// called multiple times to set multiple headers.
func WithHeader(key, value string) Option { return application.WithHeader(key, value) }

// Error represents an error returned by the Increase API itself — as
// opposed to a transport-level failure like a timeout — following the
// error shape documented at https://increase.com/documentation/api#errors.
//
// Use errors.As to recover one from a call's returned error:
//
//	_, err := client.Accounts.Close(ctx, "account_with_balance")
//	var apiErr *increase.Error
//	if errors.As(err, &apiErr) {
//		fmt.Println(apiErr.Type, apiErr.Status)
//	}
type Error = application.Error

// FieldError describes a single validation problem attributed to one
// request parameter.
type FieldError = application.FieldError

// AsAPIError extracts an *Error from err, if it is (or wraps) one.
func AsAPIError(err error) (*Error, bool) { return application.AsAPIError(err) }

// IsNotFound reports whether err is an API error representing a 404
// response — for example, retrieving an object by an ID that doesn't
// exist or that this API key can't access.
func IsNotFound(err error) bool { return application.IsNotFound(err) }

// IsRateLimited reports whether err is an API error representing a 429
// response. The client already retries these automatically (see
// WithMaxRetries); this is useful if you've disabled retries or want to
// react to rate limiting yourself.
func IsRateLimited(err error) bool { return application.IsRateLimited(err) }
