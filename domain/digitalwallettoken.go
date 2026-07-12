// This file models Increase API resources and requests for the
// DigitalWalletTokenService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// DigitalWalletToken A Digital Wallet Token is created when a user adds a Card
// to their Apple Pay or
// Google Pay app. The Digital Wallet Token can be used for purchases just like
// a
// Card.
type DigitalWalletToken struct {
	// The Digital Wallet Token identifier.
	ID string `json:"id"`
	// The identifier for the Card this Digital Wallet Token belongs to.
	CardID string `json:"card_id"`
	// The cardholder information given when the Digital Wallet Token was created.
	Cardholder DigitalWalletTokenCardholder `json:"cardholder"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Digital Wallet Token was created.
	CreatedAt time.Time `json:"created_at"`
	// If the Digital Wallet Token was declined during provisioning, details about
	// the
	// decline.
	Decline *DigitalWalletTokenDecline `json:"decline"`
	// The device that was used to create the Digital Wallet Token.
	Device DigitalWalletTokenDevice `json:"device"`
	// The redacted Dynamic Primary Account Number.
	DynamicPrimaryAccountNumber *DigitalWalletTokenDynamicPrimaryAccountNumber `json:"dynamic_primary_account_number"`
	// This indicates if payments can be made with the Digital Wallet Token.
	Status DigitalWalletTokenStatus `json:"status"`
	// The digital wallet app being used.
	TokenRequestor DigitalWalletTokenTokenRequestor `json:"token_requestor"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `digital_wallet_token`.
	Type DigitalWalletTokenType `json:"type"`
	// Updates to the Digital Wallet Token.
	Updates []DigitalWalletTokenUpdate `json:"updates"`
}

// DigitalWalletTokenCardholder the cardholder information given when the
// Digital Wallet Token was created.
type DigitalWalletTokenCardholder struct {
	// Name of the cardholder, for example "John Smith".
	Name *string `json:"name"`
}

// DigitalWalletTokenDecline if the Digital Wallet Token was declined during
// provisioning, details about the
// decline.
type DigitalWalletTokenDecline struct {
	// The reason the token provisioning was declined.
	Reason DigitalWalletTokenDeclineReason `json:"reason"`
}

// DigitalWalletTokenDevice the device that was used to create the Digital
// Wallet Token.
type DigitalWalletTokenDevice struct {
	// Device type.
	DeviceType *DigitalWalletTokenDeviceDeviceType `json:"device_type"`
	// ID assigned to the device by the digital wallet provider.
	Identifier *string `json:"identifier"`
	// IP address of the device.
	IPAddress *string `json:"ip_address"`
	// Name of the device, for example "My Work Phone".
	Name *string `json:"name"`
}

// DigitalWalletTokenDynamicPrimaryAccountNumber the redacted Dynamic Primary
// Account Number.
type DigitalWalletTokenDynamicPrimaryAccountNumber struct {
	// The first 6 digits of the token's Dynamic Primary Account Number.
	First6 string `json:"first6"`
	// The last 4 digits of the token's Dynamic Primary Account Number.
	Last4 string `json:"last4"`
}

// DigitalWalletTokenUpdate models an Increase API object.
type DigitalWalletTokenUpdate struct {
	// The status the update changed this Digital Wallet Token to.
	Status DigitalWalletTokenUpdatesStatus `json:"status"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the update happened.
	Timestamp time.Time `json:"timestamp"`
}

// DigitalWalletTokenListParams models an Increase API object.
type DigitalWalletTokenListParams struct {
	// Filter Digital Wallet Tokens to ones belonging to the specified Card.
	CardID    *string                                `json:"card_id,omitempty"`
	CreatedAt *DigitalWalletTokenListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// DigitalWalletTokenListParamsCreatedAt models an Increase API object.
type DigitalWalletTokenListParamsCreatedAt struct {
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

// DigitalWalletTokenDeclineReason the reason the token provisioning was
// declined.
type DigitalWalletTokenDeclineReason string

const (
	DigitalWalletTokenDeclineReasonCardNotActive                 DigitalWalletTokenDeclineReason = "card_not_active"
	DigitalWalletTokenDeclineReasonNoVerificationMethod          DigitalWalletTokenDeclineReason = "no_verification_method"
	DigitalWalletTokenDeclineReasonWebhookTimedOut               DigitalWalletTokenDeclineReason = "webhook_timed_out"
	DigitalWalletTokenDeclineReasonWebhookDeclined               DigitalWalletTokenDeclineReason = "webhook_declined"
	DigitalWalletTokenDeclineReasonIncorrectCardVerificationCode DigitalWalletTokenDeclineReason = "incorrect_card_verification_code"
	DigitalWalletTokenDeclineReasonDeclinedByTokenRequestor      DigitalWalletTokenDeclineReason = "declined_by_token_requestor"
)

// IsKnown reports whether DigitalWalletTokenDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalWalletTokenDeclineReason) IsKnown() bool {
	switch r {
	case DigitalWalletTokenDeclineReasonCardNotActive, DigitalWalletTokenDeclineReasonNoVerificationMethod, DigitalWalletTokenDeclineReasonWebhookTimedOut, DigitalWalletTokenDeclineReasonWebhookDeclined, DigitalWalletTokenDeclineReasonIncorrectCardVerificationCode, DigitalWalletTokenDeclineReasonDeclinedByTokenRequestor:
		return true
	}
	return false
}

// DigitalWalletTokenDeviceDeviceType device type.
type DigitalWalletTokenDeviceDeviceType string

const (
	DigitalWalletTokenDeviceDeviceTypeUnknown             DigitalWalletTokenDeviceDeviceType = "unknown"
	DigitalWalletTokenDeviceDeviceTypeMobilePhone         DigitalWalletTokenDeviceDeviceType = "mobile_phone"
	DigitalWalletTokenDeviceDeviceTypeTablet              DigitalWalletTokenDeviceDeviceType = "tablet"
	DigitalWalletTokenDeviceDeviceTypeWatch               DigitalWalletTokenDeviceDeviceType = "watch"
	DigitalWalletTokenDeviceDeviceTypeMobilephoneOrTablet DigitalWalletTokenDeviceDeviceType = "mobilephone_or_tablet"
	DigitalWalletTokenDeviceDeviceTypePc                  DigitalWalletTokenDeviceDeviceType = "pc"
	DigitalWalletTokenDeviceDeviceTypeHouseholdDevice     DigitalWalletTokenDeviceDeviceType = "household_device"
	DigitalWalletTokenDeviceDeviceTypeWearableDevice      DigitalWalletTokenDeviceDeviceType = "wearable_device"
	DigitalWalletTokenDeviceDeviceTypeAutomobileDevice    DigitalWalletTokenDeviceDeviceType = "automobile_device"
)

// IsKnown reports whether DigitalWalletTokenDeviceDeviceType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalWalletTokenDeviceDeviceType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenDeviceDeviceTypeUnknown, DigitalWalletTokenDeviceDeviceTypeMobilePhone, DigitalWalletTokenDeviceDeviceTypeTablet, DigitalWalletTokenDeviceDeviceTypeWatch, DigitalWalletTokenDeviceDeviceTypeMobilephoneOrTablet, DigitalWalletTokenDeviceDeviceTypePc, DigitalWalletTokenDeviceDeviceTypeHouseholdDevice, DigitalWalletTokenDeviceDeviceTypeWearableDevice, DigitalWalletTokenDeviceDeviceTypeAutomobileDevice:
		return true
	}
	return false
}

// DigitalWalletTokenStatus this indicates if payments can be made with the
// Digital Wallet Token.
type DigitalWalletTokenStatus string

const (
	DigitalWalletTokenStatusActive      DigitalWalletTokenStatus = "active"
	DigitalWalletTokenStatusInactive    DigitalWalletTokenStatus = "inactive"
	DigitalWalletTokenStatusSuspended   DigitalWalletTokenStatus = "suspended"
	DigitalWalletTokenStatusDeactivated DigitalWalletTokenStatus = "deactivated"
	DigitalWalletTokenStatusDeclined    DigitalWalletTokenStatus = "declined"
)

// IsKnown reports whether DigitalWalletTokenStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalWalletTokenStatus) IsKnown() bool {
	switch r {
	case DigitalWalletTokenStatusActive, DigitalWalletTokenStatusInactive, DigitalWalletTokenStatusSuspended, DigitalWalletTokenStatusDeactivated, DigitalWalletTokenStatusDeclined:
		return true
	}
	return false
}

// DigitalWalletTokenTokenRequestor the digital wallet app being used.
type DigitalWalletTokenTokenRequestor string

const (
	DigitalWalletTokenTokenRequestorApplePay   DigitalWalletTokenTokenRequestor = "apple_pay"
	DigitalWalletTokenTokenRequestorGooglePay  DigitalWalletTokenTokenRequestor = "google_pay"
	DigitalWalletTokenTokenRequestorSamsungPay DigitalWalletTokenTokenRequestor = "samsung_pay"
	DigitalWalletTokenTokenRequestorUnknown    DigitalWalletTokenTokenRequestor = "unknown"
)

// IsKnown reports whether DigitalWalletTokenTokenRequestor is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalWalletTokenTokenRequestor) IsKnown() bool {
	switch r {
	case DigitalWalletTokenTokenRequestorApplePay, DigitalWalletTokenTokenRequestorGooglePay, DigitalWalletTokenTokenRequestorSamsungPay, DigitalWalletTokenTokenRequestorUnknown:
		return true
	}
	return false
}

// DigitalWalletTokenType A constant representing the object's type. For this
// resource it will always be
// `digital_wallet_token`.
type DigitalWalletTokenType string

const (
	DigitalWalletTokenTypeDigitalWalletToken DigitalWalletTokenType = "digital_wallet_token"
)

// IsKnown reports whether DigitalWalletTokenType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalWalletTokenType) IsKnown() bool {
	return r == DigitalWalletTokenTypeDigitalWalletToken
}

// DigitalWalletTokenUpdatesStatus the status the update changed this Digital
// Wallet Token to.
type DigitalWalletTokenUpdatesStatus string

const (
	DigitalWalletTokenUpdatesStatusActive      DigitalWalletTokenUpdatesStatus = "active"
	DigitalWalletTokenUpdatesStatusInactive    DigitalWalletTokenUpdatesStatus = "inactive"
	DigitalWalletTokenUpdatesStatusSuspended   DigitalWalletTokenUpdatesStatus = "suspended"
	DigitalWalletTokenUpdatesStatusDeactivated DigitalWalletTokenUpdatesStatus = "deactivated"
	DigitalWalletTokenUpdatesStatusDeclined    DigitalWalletTokenUpdatesStatus = "declined"
)

// IsKnown reports whether DigitalWalletTokenUpdatesStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalWalletTokenUpdatesStatus) IsKnown() bool {
	switch r {
	case DigitalWalletTokenUpdatesStatusActive, DigitalWalletTokenUpdatesStatusInactive, DigitalWalletTokenUpdatesStatusSuspended, DigitalWalletTokenUpdatesStatusDeactivated, DigitalWalletTokenUpdatesStatusDeclined:
		return true
	}
	return false
}
