// This file models Increase API resources and requests for the
// LockboxRecipientService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// LockboxRecipient lockbox Recipients represent an inbox at a Lockbox Address.
// Checks received for
// a Lockbox Recipient are deposited into its associated Account.
type LockboxRecipient struct {
	// The Lockbox Recipient identifier.
	ID string `json:"id"`
	// The identifier for the Account that checks sent to this Lockbox Recipient
	// will
	// be deposited into.
	AccountID string `json:"account_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Lockbox
	// Recipient was created.
	CreatedAt time.Time `json:"created_at"`
	// The description of the Lockbox Recipient.
	Description *string `json:"description"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The identifier for the Lockbox Address where this Lockbox Recipient may
	// receive
	// physical mail.
	LockboxAddressID string `json:"lockbox_address_id"`
	// The mail stop code uniquely identifying this Lockbox Recipient at its
	// Lockbox
	// Address. It should be included in the mailing address intended for this
	// Lockbox
	// Recipient.
	MailStopCode string `json:"mail_stop_code"`
	// The name of the Lockbox Recipient.
	RecipientName *string `json:"recipient_name"`
	// The status of the Lockbox Recipient.
	Status *LockboxRecipientStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `lockbox_recipient`.
	Type LockboxRecipientType `json:"type"`
}

// LockboxRecipientCreateParams models an Increase API object.
type LockboxRecipientCreateParams struct {
	// The Account that checks sent to this Lockbox Recipient should be deposited
	// into.
	AccountID string `json:"account_id"`
	// The Lockbox Address where this Lockbox Recipient may receive mail. The
	// Lockbox
	// Address must have a `status` of `active`.
	LockboxAddressID string `json:"lockbox_address_id"`
	// The description you choose for the Lockbox Recipient.
	Description *string `json:"description,omitempty"`
	// The name of the Lockbox Recipient
	RecipientName *string `json:"recipient_name,omitempty"`
}

// LockboxRecipientUpdateParams models an Increase API object.
type LockboxRecipientUpdateParams struct {
	// The description you choose for the Lockbox Recipient.
	Description *string `json:"description,omitempty"`
	// The name of the Lockbox Recipient.
	RecipientName *string `json:"recipient_name,omitempty"`
	// The status of the Lockbox Recipient.
	Status *LockboxRecipientUpdateParamsStatus `json:"status,omitempty"`
}

// LockboxRecipientListParams models an Increase API object.
type LockboxRecipientListParams struct {
	// Filter Lockbox Recipients to those associated with the provided Account.
	AccountID *string                              `json:"account_id,omitempty"`
	CreatedAt *LockboxRecipientListParamsCreatedAt `json:"created_at,omitempty"`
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
	// Filter Lockbox Recipients to those associated with the provided Lockbox
	// Address.
	LockboxAddressID *string `json:"lockbox_address_id,omitempty"`
}

// LockboxRecipientListParamsCreatedAt models an Increase API object.
type LockboxRecipientListParamsCreatedAt struct {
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

// LockboxRecipientStatus the status of the Lockbox Recipient.
type LockboxRecipientStatus string

const (
	LockboxRecipientStatusActive   LockboxRecipientStatus = "active"
	LockboxRecipientStatusDisabled LockboxRecipientStatus = "disabled"
	LockboxRecipientStatusCanceled LockboxRecipientStatus = "canceled"
)

// IsKnown reports whether LockboxRecipientStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r LockboxRecipientStatus) IsKnown() bool {
	switch r {
	case LockboxRecipientStatusActive, LockboxRecipientStatusDisabled, LockboxRecipientStatusCanceled:
		return true
	}
	return false
}

// LockboxRecipientType A constant representing the object's type. For this
// resource it will always be
// `lockbox_recipient`.
type LockboxRecipientType string

const (
	LockboxRecipientTypeLockboxRecipient LockboxRecipientType = "lockbox_recipient"
)

// IsKnown reports whether LockboxRecipientType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r LockboxRecipientType) IsKnown() bool {
	return r == LockboxRecipientTypeLockboxRecipient
}

// LockboxRecipientUpdateParamsStatus the status of the Lockbox Recipient.
type LockboxRecipientUpdateParamsStatus string

const (
	LockboxRecipientUpdateParamsStatusActive   LockboxRecipientUpdateParamsStatus = "active"
	LockboxRecipientUpdateParamsStatusDisabled LockboxRecipientUpdateParamsStatus = "disabled"
	LockboxRecipientUpdateParamsStatusCanceled LockboxRecipientUpdateParamsStatus = "canceled"
)

// IsKnown reports whether LockboxRecipientUpdateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r LockboxRecipientUpdateParamsStatus) IsKnown() bool {
	switch r {
	case LockboxRecipientUpdateParamsStatusActive, LockboxRecipientUpdateParamsStatusDisabled, LockboxRecipientUpdateParamsStatusCanceled:
		return true
	}
	return false
}
