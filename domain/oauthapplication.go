// This file models Increase API resources and requests for the
// OAuthApplicationService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// OAuthApplication an OAuth Application lets you build an application for
// others to use with their
// Increase data. You can create an OAuth Application via the Dashboard and
// read
// information about it with the API. Learn more about OAuth
// [here](https://increase.com/documentation/oauth).
type OAuthApplication struct {
	// The OAuth Application's identifier.
	ID string `json:"id"`
	// The OAuth Application's client_id. Use this to authenticate with the OAuth
	// Application.
	ClientID string `json:"client_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp when the
	// OAuth
	// Application was created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp when the
	// OAuth
	// Application was deleted.
	DeletedAt *time.Time `json:"deleted_at"`
	// The name you chose for this OAuth Application.
	Name *string `json:"name"`
	// Whether the application is active.
	Status OAuthApplicationStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `oauth_application`.
	Type OAuthApplicationType `json:"type"`
}

// OAuthApplicationListParams models an Increase API object.
type OAuthApplicationListParams struct {
	CreatedAt *OAuthApplicationListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit  *int64                            `json:"limit,omitempty"`
	Status *OAuthApplicationListParamsStatus `json:"status,omitempty"`
}

// OAuthApplicationListParamsCreatedAt models an Increase API object.
type OAuthApplicationListParamsCreatedAt struct {
	// Return results after this [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	After *time.Time `json:"after,omitempty"`
	// Return results before this [ISO
	// 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	Before *time.Time `json:"before,omitempty"`
	// Return results on or after this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrAfter *time.Time `json:"on_or_after,omitempty"`
	// Return results on or before this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrBefore *time.Time `json:"on_or_before,omitempty"`
}

// OAuthApplicationListParamsStatus models an Increase API object.
type OAuthApplicationListParamsStatus struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []OAuthApplicationListParamsStatusIn `json:"in,omitempty"`
}

// OAuthApplicationStatus whether the application is active.
type OAuthApplicationStatus string

const (
	OAuthApplicationStatusActive  OAuthApplicationStatus = "active"
	OAuthApplicationStatusDeleted OAuthApplicationStatus = "deleted"
)

// IsKnown reports whether OAuthApplicationStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r OAuthApplicationStatus) IsKnown() bool {
	switch r {
	case OAuthApplicationStatusActive, OAuthApplicationStatusDeleted:
		return true
	}
	return false
}

// OAuthApplicationType A constant representing the object's type. For this
// resource it will always be
// `oauth_application`.
type OAuthApplicationType string

const (
	OAuthApplicationTypeOAuthApplication OAuthApplicationType = "oauth_application"
)

// IsKnown reports whether OAuthApplicationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r OAuthApplicationType) IsKnown() bool {
	return r == OAuthApplicationTypeOAuthApplication
}

// OAuthApplicationListParamsStatusIn models an Increase API object.
type OAuthApplicationListParamsStatusIn string

const (
	OAuthApplicationListParamsStatusInActive  OAuthApplicationListParamsStatusIn = "active"
	OAuthApplicationListParamsStatusInDeleted OAuthApplicationListParamsStatusIn = "deleted"
)

// IsKnown reports whether OAuthApplicationListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r OAuthApplicationListParamsStatusIn) IsKnown() bool {
	switch r {
	case OAuthApplicationListParamsStatusInActive, OAuthApplicationListParamsStatusInDeleted:
		return true
	}
	return false
}
