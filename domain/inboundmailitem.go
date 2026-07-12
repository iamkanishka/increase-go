// This file models Increase API resources and requests for the
// InboundMailItemService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// InboundMailItem inbound Mail Items represent pieces of physical mail
// delivered to a Lockbox
// Address. Increase automatically deposits checks mailed to a Lockbox
// Recipient
// into the recipient's Account. Checks that are not matched to a Lockbox
// Recipient
// must be deposited or ignored using the Action an Inbound Mail Item endpoint.
type InboundMailItem struct {
	// The Inbound Mail Item identifier.
	ID string `json:"id"`
	// The checks in the mail item.
	Checks []InboundMailItemCheck `json:"checks"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Inbound
	// Mail Item was created.
	CreatedAt time.Time `json:"created_at"`
	// The identifier for the File containing the scanned contents of the mail
	// item.
	FileID string `json:"file_id"`
	// The identifier for the Lockbox Address that received this mail item.
	LockboxAddressID string `json:"lockbox_address_id"`
	// The identifier for the Lockbox Recipient that received this mail item. For
	// mail
	// items that could not be routed to a Lockbox Recipient, this will be null.
	LockboxRecipientID *string `json:"lockbox_recipient_id"`
	// The recipient name as written on the mail item.
	RecipientName *string `json:"recipient_name"`
	// If the mail item has been rejected, why it was rejected.
	RejectionReason *InboundMailItemRejectionReason `json:"rejection_reason"`
	// If the mail item has been processed.
	Status InboundMailItemStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_mail_item`.
	Type InboundMailItemType `json:"type"`
}

// InboundMailItemCheck inbound Mail Item Checks represent the checks in an
// Inbound Mail Item.
type InboundMailItemCheck struct {
	// The amount of the check.
	Amount int64 `json:"amount"`
	// The identifier for the File containing the back of the check.
	BackFileID *string `json:"back_file_id"`
	// The identifier of the Check Deposit if this check was deposited.
	CheckDepositID *string `json:"check_deposit_id"`
	// The identifier for the File containing the front of the check.
	FrontFileID *string `json:"front_file_id"`
	// The status of the Inbound Mail Item Check.
	Status *InboundMailItemChecksStatus `json:"status"`
}

// InboundMailItemListParams models an Increase API object.
type InboundMailItemListParams struct {
	CreatedAt *InboundMailItemListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
	// Filter Inbound Mail Items to ones sent to the provided Lockbox Address.
	LockboxAddressID *string `json:"lockbox_address_id,omitempty"`
	// Filter Inbound Mail Items to ones sent to the provided Lockbox Recipient.
	LockboxRecipientID *string `json:"lockbox_recipient_id,omitempty"`
}

// InboundMailItemListParamsCreatedAt models an Increase API object.
type InboundMailItemListParamsCreatedAt struct {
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

// InboundMailItemActionParams models an Increase API object.
type InboundMailItemActionParams struct {
	// The actions to perform on the Inbound Mail Item.
	Checks []InboundMailItemActionParamsCheck `json:"checks"`
}

// InboundMailItemActionParamsCheck models an Increase API object.
type InboundMailItemActionParamsCheck struct {
	// The action to perform on the Inbound Mail Item.
	Action InboundMailItemActionParamsChecksAction `json:"action"`
	// The identifier of the Account to deposit the check into.
	AccountID *string `json:"account_id,omitempty"`
}

// InboundMailItemChecksStatus the status of the Inbound Mail Item Check.
type InboundMailItemChecksStatus string

const (
	InboundMailItemChecksStatusPending   InboundMailItemChecksStatus = "pending"
	InboundMailItemChecksStatusDeposited InboundMailItemChecksStatus = "deposited"
	InboundMailItemChecksStatusIgnored   InboundMailItemChecksStatus = "ignored"
)

// IsKnown reports whether InboundMailItemChecksStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundMailItemChecksStatus) IsKnown() bool {
	switch r {
	case InboundMailItemChecksStatusPending, InboundMailItemChecksStatusDeposited, InboundMailItemChecksStatusIgnored:
		return true
	}
	return false
}

// InboundMailItemRejectionReason if the mail item has been rejected, why it
// was rejected.
type InboundMailItemRejectionReason string

const (
	InboundMailItemRejectionReasonNoMatchingLockbox         InboundMailItemRejectionReason = "no_matching_lockbox"
	InboundMailItemRejectionReasonNoCheck                   InboundMailItemRejectionReason = "no_check"
	InboundMailItemRejectionReasonLockboxNotActive          InboundMailItemRejectionReason = "lockbox_not_active"
	InboundMailItemRejectionReasonLockboxAddressNotActive   InboundMailItemRejectionReason = "lockbox_address_not_active"
	InboundMailItemRejectionReasonLockboxRecipientNotActive InboundMailItemRejectionReason = "lockbox_recipient_not_active"
)

// IsKnown reports whether InboundMailItemRejectionReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundMailItemRejectionReason) IsKnown() bool {
	switch r {
	case InboundMailItemRejectionReasonNoMatchingLockbox, InboundMailItemRejectionReasonNoCheck, InboundMailItemRejectionReasonLockboxNotActive, InboundMailItemRejectionReasonLockboxAddressNotActive, InboundMailItemRejectionReasonLockboxRecipientNotActive:
		return true
	}
	return false
}

// InboundMailItemStatus if the mail item has been processed.
type InboundMailItemStatus string

const (
	InboundMailItemStatusPending   InboundMailItemStatus = "pending"
	InboundMailItemStatusProcessed InboundMailItemStatus = "processed"
	InboundMailItemStatusRejected  InboundMailItemStatus = "rejected"
)

// IsKnown reports whether InboundMailItemStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundMailItemStatus) IsKnown() bool {
	switch r {
	case InboundMailItemStatusPending, InboundMailItemStatusProcessed, InboundMailItemStatusRejected:
		return true
	}
	return false
}

// InboundMailItemType A constant representing the object's type. For this
// resource it will always be
// `inbound_mail_item`.
type InboundMailItemType string

const (
	InboundMailItemTypeInboundMailItem InboundMailItemType = "inbound_mail_item"
)

// IsKnown reports whether InboundMailItemType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundMailItemType) IsKnown() bool {
	return r == InboundMailItemTypeInboundMailItem
}

// InboundMailItemActionParamsChecksAction the action to perform on the Inbound
// Mail Item.
type InboundMailItemActionParamsChecksAction string

const (
	InboundMailItemActionParamsChecksActionDeposit InboundMailItemActionParamsChecksAction = "deposit"
	InboundMailItemActionParamsChecksActionIgnore  InboundMailItemActionParamsChecksAction = "ignore"
)

// IsKnown reports whether InboundMailItemActionParamsChecksAction is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundMailItemActionParamsChecksAction) IsKnown() bool {
	switch r {
	case InboundMailItemActionParamsChecksActionDeposit, InboundMailItemActionParamsChecksActionIgnore:
		return true
	}
	return false
}
