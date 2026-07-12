// This file models Increase API resources and requests for the
// InboundFednowTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// InboundFednowTransfer an Inbound FedNow Transfer is a FedNow transfer
// initiated outside of Increase to
// your account.
type InboundFednowTransfer struct {
	// The inbound FedNow transfer's identifier.
	ID string `json:"id"`
	// The Account to which the transfer was sent.
	AccountID string `json:"account_id"`
	// The identifier of the Account Number to which this transfer was sent.
	AccountNumberID string `json:"account_number_id"`
	// The amount in USD cents.
	Amount int64 `json:"amount"`
	// If your transfer is confirmed, this will contain details of the
	// confirmation.
	Confirmation *InboundFednowTransferConfirmation `json:"confirmation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// The name the sender of the transfer specified as the recipient of the
	// transfer.
	CreditorName string `json:"creditor_name"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the
	// transfer's
	// currency. This will always be "USD" for a FedNow transfer.
	Currency InboundFednowTransferCurrency `json:"currency"`
	// The account number of the account that sent the transfer.
	DebtorAccountNumber string `json:"debtor_account_number"`
	// The name provided by the sender of the transfer.
	DebtorName string `json:"debtor_name"`
	// The routing number of the account that sent the transfer.
	DebtorRoutingNumber string `json:"debtor_routing_number"`
	// If your transfer is declined, this will contain details of the decline.
	Decline *InboundFednowTransferDecline `json:"decline"`
	// The lifecycle status of the transfer.
	Status InboundFednowTransferStatus `json:"status"`
	// The identifier of the Transaction object created when the transfer was
	// confirmed.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_fednow_transfer`.
	Type InboundFednowTransferType `json:"type"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the transfer.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference"`
	// Additional information included with the transfer.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information"`
}

// InboundFednowTransferConfirmation if your transfer is confirmed, this will
// contain details of the confirmation.
type InboundFednowTransferConfirmation struct {
	// The identifier of the FedNow Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// InboundFednowTransferDecline if your transfer is declined, this will contain
// details of the decline.
type InboundFednowTransferDecline struct {
	// Why the transfer was declined.
	Reason InboundFednowTransferDeclineReason `json:"reason"`
	// The identifier of the FedNow Transfer that led to this declined transaction.
	TransferID string `json:"transfer_id"`
}

// InboundFednowTransferListParams models an Increase API object.
type InboundFednowTransferListParams struct {
	// Filter Inbound FedNow Transfers to those belonging to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter Inbound FedNow Transfers to ones belonging to the specified Account
	// Number.
	AccountNumberID *string                                   `json:"account_number_id,omitempty"`
	CreatedAt       *InboundFednowTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// InboundFednowTransferListParamsCreatedAt models an Increase API object.
type InboundFednowTransferListParamsCreatedAt struct {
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

// InboundFednowTransferCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the transfer's
// currency. This will always be "USD" for a FedNow transfer.
type InboundFednowTransferCurrency string

const (
	InboundFednowTransferCurrencyUsd InboundFednowTransferCurrency = "USD"
)

// IsKnown reports whether InboundFednowTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundFednowTransferCurrency) IsKnown() bool {
	return r == InboundFednowTransferCurrencyUsd
}

// InboundFednowTransferDeclineReason why the transfer was declined.
type InboundFednowTransferDeclineReason string

const (
	InboundFednowTransferDeclineReasonAccountNumberCanceled InboundFednowTransferDeclineReason = "account_number_canceled"
	InboundFednowTransferDeclineReasonAccountNumberDisabled InboundFednowTransferDeclineReason = "account_number_disabled"
	InboundFednowTransferDeclineReasonAccountRestricted     InboundFednowTransferDeclineReason = "account_restricted"
	InboundFednowTransferDeclineReasonGroupLocked           InboundFednowTransferDeclineReason = "group_locked"
	InboundFednowTransferDeclineReasonEntityNotActive       InboundFednowTransferDeclineReason = "entity_not_active"
	InboundFednowTransferDeclineReasonFednowNotEnabled      InboundFednowTransferDeclineReason = "fednow_not_enabled"
)

// IsKnown reports whether InboundFednowTransferDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundFednowTransferDeclineReason) IsKnown() bool {
	switch r {
	case InboundFednowTransferDeclineReasonAccountNumberCanceled, InboundFednowTransferDeclineReasonAccountNumberDisabled, InboundFednowTransferDeclineReasonAccountRestricted, InboundFednowTransferDeclineReasonGroupLocked, InboundFednowTransferDeclineReasonEntityNotActive, InboundFednowTransferDeclineReasonFednowNotEnabled:
		return true
	}
	return false
}

// InboundFednowTransferStatus the lifecycle status of the transfer.
type InboundFednowTransferStatus string

const (
	InboundFednowTransferStatusPendingConfirming InboundFednowTransferStatus = "pending_confirming"
	InboundFednowTransferStatusTimedOut          InboundFednowTransferStatus = "timed_out"
	InboundFednowTransferStatusConfirmed         InboundFednowTransferStatus = "confirmed"
	InboundFednowTransferStatusDeclined          InboundFednowTransferStatus = "declined"
	InboundFednowTransferStatusRequiresAttention InboundFednowTransferStatus = "requires_attention"
)

// IsKnown reports whether InboundFednowTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundFednowTransferStatus) IsKnown() bool {
	switch r {
	case InboundFednowTransferStatusPendingConfirming, InboundFednowTransferStatusTimedOut, InboundFednowTransferStatusConfirmed, InboundFednowTransferStatusDeclined, InboundFednowTransferStatusRequiresAttention:
		return true
	}
	return false
}

// InboundFednowTransferType A constant representing the object's type. For
// this resource it will always be
// `inbound_fednow_transfer`.
type InboundFednowTransferType string

const (
	InboundFednowTransferTypeInboundFednowTransfer InboundFednowTransferType = "inbound_fednow_transfer"
)

// IsKnown reports whether InboundFednowTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundFednowTransferType) IsKnown() bool {
	return r == InboundFednowTransferTypeInboundFednowTransfer
}
