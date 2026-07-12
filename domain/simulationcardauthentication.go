// This file models Increase API resources and requests for the
// SimulationCardAuthenticationService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardAuthenticationCreateParams models an Increase API object.
type SimulationCardAuthenticationCreateParams struct {
	// The identifier of the Card to be authorized.
	CardID string `json:"card_id"`
	// The category of the card authentication attempt.
	Category *SimulationCardAuthenticationCreateParamsCategory `json:"category,omitempty"`
	// The device channel of the card authentication attempt.
	DeviceChannel *SimulationCardAuthenticationCreateParamsDeviceChannel `json:"device_channel,omitempty"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the
	// card
	// is transacting with.
	MerchantAcceptorID *string `json:"merchant_acceptor_id,omitempty"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode *string `json:"merchant_category_code,omitempty"`
	// The country the merchant resides in.
	MerchantCountry *string `json:"merchant_country,omitempty"`
	// The name of the merchant
	MerchantName *string `json:"merchant_name,omitempty"`
	// The purchase amount in cents.
	PurchaseAmount *int64 `json:"purchase_amount,omitempty"`
}

// SimulationCardAuthenticationChallengeAttemptsParams models an Increase API
// object.
type SimulationCardAuthenticationChallengeAttemptsParams struct {
	// The one-time code to be validated.
	OneTimeCode string `json:"one_time_code"`
}

// SimulationCardAuthenticationCreateParamsCategory the category of the card
// authentication attempt.
type SimulationCardAuthenticationCreateParamsCategory string

const (
	SimulationCardAuthenticationCreateParamsCategoryPaymentAuthentication    SimulationCardAuthenticationCreateParamsCategory = "payment_authentication"
	SimulationCardAuthenticationCreateParamsCategoryNonPaymentAuthentication SimulationCardAuthenticationCreateParamsCategory = "non_payment_authentication"
)

// IsKnown reports whether SimulationCardAuthenticationCreateParamsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardAuthenticationCreateParamsCategory) IsKnown() bool {
	switch r {
	case SimulationCardAuthenticationCreateParamsCategoryPaymentAuthentication, SimulationCardAuthenticationCreateParamsCategoryNonPaymentAuthentication:
		return true
	}
	return false
}

// SimulationCardAuthenticationCreateParamsDeviceChannel the device channel of
// the card authentication attempt.
type SimulationCardAuthenticationCreateParamsDeviceChannel string

const (
	SimulationCardAuthenticationCreateParamsDeviceChannelApp                       SimulationCardAuthenticationCreateParamsDeviceChannel = "app"
	SimulationCardAuthenticationCreateParamsDeviceChannelBrowser                   SimulationCardAuthenticationCreateParamsDeviceChannel = "browser"
	SimulationCardAuthenticationCreateParamsDeviceChannelThreeDSRequestorInitiated SimulationCardAuthenticationCreateParamsDeviceChannel = "three_ds_requestor_initiated"
)

// IsKnown reports whether SimulationCardAuthenticationCreateParamsDeviceChannel is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardAuthenticationCreateParamsDeviceChannel) IsKnown() bool {
	switch r {
	case SimulationCardAuthenticationCreateParamsDeviceChannelApp, SimulationCardAuthenticationCreateParamsDeviceChannelBrowser, SimulationCardAuthenticationCreateParamsDeviceChannelThreeDSRequestorInitiated:
		return true
	}
	return false
}
