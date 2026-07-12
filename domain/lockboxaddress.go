// This file models Increase API resources and requests for the
// LockboxAddressService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// LockboxAddress lockbox Addresses are physical locations that can receive
// mail containing paper
// checks. A Lockbox Address is not itself linked to an Account; Lockbox
// Recipients
// determine where checks received at the address are deposited. Lockbox
// Addresses
// are created with a `pending` status and a null `address`. Increase generates
// the
// mailing address shortly after creation, at which point the status becomes
// `active`.
type LockboxAddress struct {
	// The Lockbox Address identifier.
	ID string `json:"id"`
	// The mailing address for the Lockbox Address. It will be present after
	// Increase
	// generates it.
	Address *LockboxAddressAddress `json:"address"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Lockbox
	// Address was created.
	CreatedAt time.Time `json:"created_at"`
	// The description you choose for the Lockbox Address.
	Description *string `json:"description"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The status of the Lockbox Address.
	Status LockboxAddressStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `lockbox_address`.
	Type LockboxAddressType `json:"type"`
}

// LockboxAddressAddress the mailing address for the Lockbox Address. It will
// be present after Increase
// generates it.
type LockboxAddressAddress struct {
	// The city of the address.
	City string `json:"city"`
	// The first line of the address.
	Line1 string `json:"line1"`
	// The second line of the address.
	Line2 string `json:"line2"`
	// The postal code of the address.
	PostalCode string `json:"postal_code"`
	// The two-letter United States Postal Service (USPS) abbreviation for the
	// state of
	// the address.
	State string `json:"state"`
}

// LockboxAddressCreateParams models an Increase API object.
type LockboxAddressCreateParams struct {
	// The description you choose for the Lockbox Address.
	Description *string `json:"description,omitempty"`
}

// LockboxAddressUpdateParams models an Increase API object.
type LockboxAddressUpdateParams struct {
	// The description you choose for the Lockbox Address.
	Description *string `json:"description,omitempty"`
	// The status of the Lockbox Address.
	Status *LockboxAddressUpdateParamsStatus `json:"status,omitempty"`
}

// LockboxAddressListParams models an Increase API object.
type LockboxAddressListParams struct {
	CreatedAt *LockboxAddressListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that
	// a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// LockboxAddressListParamsCreatedAt models an Increase API object.
type LockboxAddressListParamsCreatedAt struct {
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

// LockboxAddressStatus the status of the Lockbox Address.
type LockboxAddressStatus string

const (
	LockboxAddressStatusPending  LockboxAddressStatus = "pending"
	LockboxAddressStatusActive   LockboxAddressStatus = "active"
	LockboxAddressStatusDisabled LockboxAddressStatus = "disabled"
	LockboxAddressStatusCanceled LockboxAddressStatus = "canceled"
)

// IsKnown reports whether LockboxAddressStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r LockboxAddressStatus) IsKnown() bool {
	switch r {
	case LockboxAddressStatusPending, LockboxAddressStatusActive, LockboxAddressStatusDisabled, LockboxAddressStatusCanceled:
		return true
	}
	return false
}

// LockboxAddressType A constant representing the object's type. For this
// resource it will always be
// `lockbox_address`.
type LockboxAddressType string

const (
	LockboxAddressTypeLockboxAddress LockboxAddressType = "lockbox_address"
)

// IsKnown reports whether LockboxAddressType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r LockboxAddressType) IsKnown() bool {
	return r == LockboxAddressTypeLockboxAddress
}

// LockboxAddressUpdateParamsStatus the status of the Lockbox Address.
type LockboxAddressUpdateParamsStatus string

const (
	LockboxAddressUpdateParamsStatusActive   LockboxAddressUpdateParamsStatus = "active"
	LockboxAddressUpdateParamsStatusDisabled LockboxAddressUpdateParamsStatus = "disabled"
	LockboxAddressUpdateParamsStatusCanceled LockboxAddressUpdateParamsStatus = "canceled"
)

// IsKnown reports whether LockboxAddressUpdateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r LockboxAddressUpdateParamsStatus) IsKnown() bool {
	switch r {
	case LockboxAddressUpdateParamsStatusActive, LockboxAddressUpdateParamsStatusDisabled, LockboxAddressUpdateParamsStatusCanceled:
		return true
	}
	return false
}
