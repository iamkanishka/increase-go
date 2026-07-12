package application

import (
	"errors"

	"github.com/iamkanishka/increase-go/internal/infrastructure/apierror"
)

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
type Error = apierror.Error

// FieldError describes a single validation problem attributed to one
// request parameter.
type FieldError = apierror.FieldError

// AsAPIError extracts an *Error from err, if it is (or wraps) one.
func AsAPIError(err error) (*Error, bool) {
	var apiErr *Error
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// IsNotFound reports whether err is an API error representing a 404
// response — for example, retrieving an object by an ID that doesn't
// exist or that this API key can't access.
func IsNotFound(err error) bool {
	apiErr, ok := AsAPIError(err)
	return ok && apiErr.IsNotFound()
}

// IsRateLimited reports whether err is an API error representing a 429
// response. The client already retries these automatically (see
// WithMaxRetries); this is useful if you've disabled retries or want to
// react to rate limiting yourself.
func IsRateLimited(err error) bool {
	apiErr, ok := AsAPIError(err)
	return ok && apiErr.IsRateLimited()
}
