// This file models Increase API resources and requests for the
// InboundRealTimePaymentsTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// InboundRealTimePaymentsTransfer an Inbound Real-Time Payments Transfer is a
// Real-Time Payments transfer
// initiated outside of Increase to your account.
type InboundRealTimePaymentsTransfer struct {
	// The inbound Real-Time Payments transfer's identifier.
	ID string `json:"id"`
	// The Account to which the transfer was sent.
	AccountID string `json:"account_id"`
	// The identifier of the Account Number to which this transfer was sent.
	AccountNumberID string `json:"account_number_id"`
	// The amount in USD cents.
	Amount int64 `json:"amount"`
	// If your transfer is confirmed, this will contain details of the
	// confirmation.
	Confirmation *InboundRealTimePaymentsTransferConfirmation `json:"confirmation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// The name the sender of the transfer specified as the recipient of the
	// transfer.
	CreditorName string `json:"creditor_name"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the
	// transfer's
	// currency. This will always be "USD" for a Real-Time Payments transfer.
	Currency InboundRealTimePaymentsTransferCurrency `json:"currency"`
	// The account number of the account that sent the transfer.
	DebtorAccountNumber string `json:"debtor_account_number"`
	// The name provided by the sender of the transfer.
	DebtorName string `json:"debtor_name"`
	// The routing number of the account that sent the transfer.
	DebtorRoutingNumber string `json:"debtor_routing_number"`
	// If your transfer is declined, this will contain details of the decline.
	Decline *InboundRealTimePaymentsTransferDecline `json:"decline"`
	// The lifecycle status of the transfer.
	Status InboundRealTimePaymentsTransferStatus `json:"status"`
	// The Real-Time Payments network identification of the transfer.
	TransactionIdentification string `json:"transaction_identification"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_real_time_payments_transfer`.
	Type InboundRealTimePaymentsTransferType `json:"type"`
	// Additional information included with the transfer.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information"`
}

// InboundRealTimePaymentsTransferConfirmation if your transfer is confirmed,
// this will contain details of the confirmation.
type InboundRealTimePaymentsTransferConfirmation struct {
	// The time at which the transfer was confirmed.
	ConfirmedAt time.Time `json:"confirmed_at"`
	// The id of the transaction for the confirmed transfer.
	TransactionID string `json:"transaction_id"`
}

// InboundRealTimePaymentsTransferDecline if your transfer is declined, this
// will contain details of the decline.
type InboundRealTimePaymentsTransferDecline struct {
	// The time at which the transfer was declined.
	DeclinedAt time.Time `json:"declined_at"`
	// The id of the transaction for the declined transfer.
	DeclinedTransactionID string `json:"declined_transaction_id"`
	// The reason for the transfer decline.
	Reason InboundRealTimePaymentsTransferDeclineReason `json:"reason"`
}

// InboundRealTimePaymentsTransferListParams models an Increase API object.
type InboundRealTimePaymentsTransferListParams struct {
	// Filter Inbound Real-Time Payments Transfers to those belonging to the
	// specified
	// Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter Inbound Real-Time Payments Transfers to ones belonging to the
	// specified
	// Account Number.
	AccountNumberID *string                                             `json:"account_number_id,omitempty"`
	CreatedAt       *InboundRealTimePaymentsTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// InboundRealTimePaymentsTransferListParamsCreatedAt models an Increase API
// object.
type InboundRealTimePaymentsTransferListParamsCreatedAt struct {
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

// InboundRealTimePaymentsTransferCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the transfer's
// currency. This will always be "USD" for a Real-Time Payments transfer.
type InboundRealTimePaymentsTransferCurrency string

const (
	InboundRealTimePaymentsTransferCurrencyUsd InboundRealTimePaymentsTransferCurrency = "USD"
)

// IsKnown reports whether InboundRealTimePaymentsTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundRealTimePaymentsTransferCurrency) IsKnown() bool {
	return r == InboundRealTimePaymentsTransferCurrencyUsd
}

// InboundRealTimePaymentsTransferDeclineReason the reason for the transfer
// decline.
type InboundRealTimePaymentsTransferDeclineReason string

const (
	InboundRealTimePaymentsTransferDeclineReasonAccountNumberCanceled      InboundRealTimePaymentsTransferDeclineReason = "account_number_canceled"
	InboundRealTimePaymentsTransferDeclineReasonAccountNumberDisabled      InboundRealTimePaymentsTransferDeclineReason = "account_number_disabled"
	InboundRealTimePaymentsTransferDeclineReasonAccountRestricted          InboundRealTimePaymentsTransferDeclineReason = "account_restricted"
	InboundRealTimePaymentsTransferDeclineReasonGroupLocked                InboundRealTimePaymentsTransferDeclineReason = "group_locked"
	InboundRealTimePaymentsTransferDeclineReasonEntityNotActive            InboundRealTimePaymentsTransferDeclineReason = "entity_not_active"
	InboundRealTimePaymentsTransferDeclineReasonRealTimePaymentsNotEnabled InboundRealTimePaymentsTransferDeclineReason = "real_time_payments_not_enabled"
)

// IsKnown reports whether InboundRealTimePaymentsTransferDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundRealTimePaymentsTransferDeclineReason) IsKnown() bool {
	switch r {
	case InboundRealTimePaymentsTransferDeclineReasonAccountNumberCanceled, InboundRealTimePaymentsTransferDeclineReasonAccountNumberDisabled, InboundRealTimePaymentsTransferDeclineReasonAccountRestricted, InboundRealTimePaymentsTransferDeclineReasonGroupLocked, InboundRealTimePaymentsTransferDeclineReasonEntityNotActive, InboundRealTimePaymentsTransferDeclineReasonRealTimePaymentsNotEnabled:
		return true
	}
	return false
}

// InboundRealTimePaymentsTransferStatus the lifecycle status of the transfer.
type InboundRealTimePaymentsTransferStatus string

const (
	InboundRealTimePaymentsTransferStatusPendingConfirming InboundRealTimePaymentsTransferStatus = "pending_confirming"
	InboundRealTimePaymentsTransferStatusTimedOut          InboundRealTimePaymentsTransferStatus = "timed_out"
	InboundRealTimePaymentsTransferStatusConfirmed         InboundRealTimePaymentsTransferStatus = "confirmed"
	InboundRealTimePaymentsTransferStatusDeclined          InboundRealTimePaymentsTransferStatus = "declined"
)

// IsKnown reports whether InboundRealTimePaymentsTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundRealTimePaymentsTransferStatus) IsKnown() bool {
	switch r {
	case InboundRealTimePaymentsTransferStatusPendingConfirming, InboundRealTimePaymentsTransferStatusTimedOut, InboundRealTimePaymentsTransferStatusConfirmed, InboundRealTimePaymentsTransferStatusDeclined:
		return true
	}
	return false
}

// InboundRealTimePaymentsTransferType A constant representing the object's
// type. For this resource it will always be
// `inbound_real_time_payments_transfer`.
type InboundRealTimePaymentsTransferType string

const (
	InboundRealTimePaymentsTransferTypeInboundRealTimePaymentsTransfer InboundRealTimePaymentsTransferType = "inbound_real_time_payments_transfer"
)

// IsKnown reports whether InboundRealTimePaymentsTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundRealTimePaymentsTransferType) IsKnown() bool {
	return r == InboundRealTimePaymentsTransferTypeInboundRealTimePaymentsTransfer
}
