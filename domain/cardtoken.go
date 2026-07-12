// This file models Increase API resources and requests for the
// CardTokenService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CardToken card Tokens represent a tokenized card number that can be used for
// Card Push
// Transfers and Card Validations.
type CardToken struct {
	// The Card Token's identifier.
	ID string `json:"id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the card token was created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date when the card
	// expires.
	ExpirationDate time.Time `json:"expiration_date"`
	// The last 4 digits of the card number.
	Last4 string `json:"last4"`
	// The length of the card number.
	Length int64 `json:"length"`
	// The prefix of the card number, usually 8 digits.
	Prefix string `json:"prefix"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_token`.
	Type CardTokenType `json:"type"`
}

// CardTokenCapabilities the capabilities of a Card Token describe whether the
// card can be used for
// specific operations, such as Card Push Transfers. The capabilities can
// change
// over time based on the issuing bank's configuration of the card range.
type CardTokenCapabilities struct {
	// Each route represent a path e.g., a push transfer can take.
	Routes []CardTokenCapabilitiesRoute `json:"routes"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_token_capabilities`.
	Type CardTokenCapabilitiesType `json:"type"`
}

// CardTokenCapabilitiesRoute models an Increase API object.
type CardTokenCapabilitiesRoute struct {
	// Whether you can push funds to the card using cross-border Card Push
	// Transfers.
	CrossBorderPushTransfers CardTokenCapabilitiesRoutesCrossBorderPushTransfers `json:"cross_border_push_transfers"`
	// Whether you can push funds to the card using domestic Card Push Transfers.
	DomesticPushTransfers CardTokenCapabilitiesRoutesDomesticPushTransfers `json:"domestic_push_transfers"`
	// The ISO-3166-1 alpha-2 country code of the card's issuing bank.
	IssuerCountry string `json:"issuer_country"`
	// The card network route the capabilities apply to.
	Route CardTokenCapabilitiesRoutesRoute `json:"route"`
}

// CardTokenListParams models an Increase API object.
type CardTokenListParams struct {
	CreatedAt *CardTokenListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// CardTokenListParamsCreatedAt models an Increase API object.
type CardTokenListParamsCreatedAt struct {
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

// CardTokenType A constant representing the object's type. For this resource
// it will always be
// `card_token`.
type CardTokenType string

const (
	CardTokenTypeCardToken CardTokenType = "card_token"
)

// IsKnown reports whether CardTokenType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardTokenType) IsKnown() bool {
	return r == CardTokenTypeCardToken
}

// CardTokenCapabilitiesRoutesCrossBorderPushTransfers whether you can push
// funds to the card using cross-border Card Push Transfers.
type CardTokenCapabilitiesRoutesCrossBorderPushTransfers string

const (
	CardTokenCapabilitiesRoutesCrossBorderPushTransfersSupported    CardTokenCapabilitiesRoutesCrossBorderPushTransfers = "supported"
	CardTokenCapabilitiesRoutesCrossBorderPushTransfersNotSupported CardTokenCapabilitiesRoutesCrossBorderPushTransfers = "not_supported"
)

// IsKnown reports whether CardTokenCapabilitiesRoutesCrossBorderPushTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardTokenCapabilitiesRoutesCrossBorderPushTransfers) IsKnown() bool {
	switch r {
	case CardTokenCapabilitiesRoutesCrossBorderPushTransfersSupported, CardTokenCapabilitiesRoutesCrossBorderPushTransfersNotSupported:
		return true
	}
	return false
}

// CardTokenCapabilitiesRoutesDomesticPushTransfers whether you can push funds
// to the card using domestic Card Push Transfers.
type CardTokenCapabilitiesRoutesDomesticPushTransfers string

const (
	CardTokenCapabilitiesRoutesDomesticPushTransfersSupported    CardTokenCapabilitiesRoutesDomesticPushTransfers = "supported"
	CardTokenCapabilitiesRoutesDomesticPushTransfersNotSupported CardTokenCapabilitiesRoutesDomesticPushTransfers = "not_supported"
)

// IsKnown reports whether CardTokenCapabilitiesRoutesDomesticPushTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardTokenCapabilitiesRoutesDomesticPushTransfers) IsKnown() bool {
	switch r {
	case CardTokenCapabilitiesRoutesDomesticPushTransfersSupported, CardTokenCapabilitiesRoutesDomesticPushTransfersNotSupported:
		return true
	}
	return false
}

// CardTokenCapabilitiesRoutesRoute the card network route the capabilities
// apply to.
type CardTokenCapabilitiesRoutesRoute string

const (
	CardTokenCapabilitiesRoutesRouteVisa       CardTokenCapabilitiesRoutesRoute = "visa"
	CardTokenCapabilitiesRoutesRouteMastercard CardTokenCapabilitiesRoutesRoute = "mastercard"
	CardTokenCapabilitiesRoutesRoutePulse      CardTokenCapabilitiesRoutesRoute = "pulse"
)

// IsKnown reports whether CardTokenCapabilitiesRoutesRoute is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardTokenCapabilitiesRoutesRoute) IsKnown() bool {
	switch r {
	case CardTokenCapabilitiesRoutesRouteVisa, CardTokenCapabilitiesRoutesRouteMastercard, CardTokenCapabilitiesRoutesRoutePulse:
		return true
	}
	return false
}

// CardTokenCapabilitiesType A constant representing the object's type. For
// this resource it will always be
// `card_token_capabilities`.
type CardTokenCapabilitiesType string

const (
	CardTokenCapabilitiesTypeCardTokenCapabilities CardTokenCapabilitiesType = "card_token_capabilities"
)

// IsKnown reports whether CardTokenCapabilitiesType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardTokenCapabilitiesType) IsKnown() bool {
	return r == CardTokenCapabilitiesTypeCardTokenCapabilities
}
