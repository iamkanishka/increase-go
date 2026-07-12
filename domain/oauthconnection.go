// This file models Increase API resources and requests for the
// OAuthConnectionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// OAuthConnection when a user authorizes your OAuth application, an OAuth
// Connection object is
// created. Learn more about OAuth
// [here](https://increase.com/documentation/oauth).
type OAuthConnection struct {
	// The OAuth Connection's identifier.
	ID string `json:"id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp when the
	// OAuth
	// Connection was created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp when the
	// OAuth
	// Connection was deleted.
	DeletedAt *time.Time `json:"deleted_at"`
	// The identifier of the Group that has authorized your OAuth application.
	GroupID string `json:"group_id"`
	// The identifier of the OAuth application this connection is for.
	OAuthApplicationID string `json:"oauth_application_id"`
	// Whether the connection is active.
	Status OAuthConnectionStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `oauth_connection`.
	Type OAuthConnectionType `json:"type"`
}

// OAuthConnectionListParams models an Increase API object.
type OAuthConnectionListParams struct {
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
	// Filter results to only include OAuth Connections for a specific OAuth
	// Application.
	OAuthApplicationID *string                          `json:"oauth_application_id,omitempty"`
	Status             *OAuthConnectionListParamsStatus `json:"status,omitempty"`
}

// OAuthConnectionListParamsStatus models an Increase API object.
type OAuthConnectionListParamsStatus struct {
	// Filter to OAuth Connections by their status. By default, return only the
	// `active` ones. For GET requests, this should be encoded as a comma-delimited
	// string, such as `?in=one,two,three`.
	In []OAuthConnectionListParamsStatusIn `json:"in,omitempty"`
}

// OAuthConnectionStatus whether the connection is active.
type OAuthConnectionStatus string

const (
	OAuthConnectionStatusActive   OAuthConnectionStatus = "active"
	OAuthConnectionStatusInactive OAuthConnectionStatus = "inactive"
)

// IsKnown reports whether OAuthConnectionStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r OAuthConnectionStatus) IsKnown() bool {
	switch r {
	case OAuthConnectionStatusActive, OAuthConnectionStatusInactive:
		return true
	}
	return false
}

// OAuthConnectionType A constant representing the object's type. For this
// resource it will always be
// `oauth_connection`.
type OAuthConnectionType string

const (
	OAuthConnectionTypeOAuthConnection OAuthConnectionType = "oauth_connection"
)

// IsKnown reports whether OAuthConnectionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r OAuthConnectionType) IsKnown() bool {
	return r == OAuthConnectionTypeOAuthConnection
}

// OAuthConnectionListParamsStatusIn models an Increase API object.
type OAuthConnectionListParamsStatusIn string

const (
	OAuthConnectionListParamsStatusInActive   OAuthConnectionListParamsStatusIn = "active"
	OAuthConnectionListParamsStatusInInactive OAuthConnectionListParamsStatusIn = "inactive"
)

// IsKnown reports whether OAuthConnectionListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r OAuthConnectionListParamsStatusIn) IsKnown() bool {
	switch r {
	case OAuthConnectionListParamsStatusInActive, OAuthConnectionListParamsStatusInInactive:
		return true
	}
	return false
}
