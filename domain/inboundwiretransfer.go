// This file models Increase API resources and requests for the
// InboundWireTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// InboundWireTransfer an Inbound Wire Transfer is a wire transfer initiated
// outside of Increase to
// your account.
type InboundWireTransfer struct {
	// The inbound wire transfer's identifier.
	ID string `json:"id"`
	// If the transfer is accepted, this will contain details of the acceptance.
	Acceptance *InboundWireTransferAcceptance `json:"acceptance"`
	// The Account to which the transfer belongs.
	AccountID string `json:"account_id"`
	// The identifier of the Account Number to which this transfer was sent.
	AccountNumberID string `json:"account_number_id"`
	// The amount in USD cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the inbound wire transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// A free-form address field set by the sender.
	CreditorAddressLine1 *string `json:"creditor_address_line1"`
	// A free-form address field set by the sender.
	CreditorAddressLine2 *string `json:"creditor_address_line2"`
	// A free-form address field set by the sender.
	CreditorAddressLine3 *string `json:"creditor_address_line3"`
	// A name set by the sender.
	CreditorName *string `json:"creditor_name"`
	// A free-form address field set by the sender.
	DebtorAddressLine1 *string `json:"debtor_address_line1"`
	// A free-form address field set by the sender.
	DebtorAddressLine2 *string `json:"debtor_address_line2"`
	// A free-form address field set by the sender.
	DebtorAddressLine3 *string `json:"debtor_address_line3"`
	// A name set by the sender.
	DebtorName *string `json:"debtor_name"`
	// An Increase-constructed description of the transfer.
	Description string `json:"description"`
	// A free-form reference string set by the sender, to help identify the
	// transfer.
	EndToEndIdentification *string `json:"end_to_end_identification"`
	// A unique identifier available to the originating and receiving banks,
	// commonly
	// abbreviated as IMAD. It is created when the wire is submitted to the Fedwire
	// service and is helpful when debugging wires with the originating bank.
	InputMessageAccountabilityData *string `json:"input_message_accountability_data"`
	// The American Banking Association (ABA) routing number of the bank that sent
	// the
	// wire.
	InstructingAgentRoutingNumber *string `json:"instructing_agent_routing_number"`
	// The sending bank's identifier for the wire transfer.
	InstructionIdentification *string `json:"instruction_identification"`
	// The reason for the wire transfer, as set by the sender.
	Purpose *string `json:"purpose"`
	// If the transfer is reversed, this will contain details of the reversal.
	Reversal *InboundWireTransferReversal `json:"reversal"`
	// The status of the transfer.
	Status InboundWireTransferStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_wire_transfer`.
	Type InboundWireTransferType `json:"type"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the transfer.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference"`
	// A free-form message set by the sender.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information"`
	// The wire drawdown request the inbound wire transfer is fulfilling.
	WireDrawdownRequestID *string `json:"wire_drawdown_request_id"`
}

// InboundWireTransferAcceptance if the transfer is accepted, this will contain
// details of the acceptance.
type InboundWireTransferAcceptance struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was accepted.
	AcceptedAt time.Time `json:"accepted_at"`
	// The identifier of the transaction for the accepted transfer.
	TransactionID string `json:"transaction_id"`
}

// InboundWireTransferReversal if the transfer is reversed, this will contain
// details of the reversal.
type InboundWireTransferReversal struct {
	// The reason for the reversal.
	Reason InboundWireTransferReversalReason `json:"reason"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was reversed.
	ReversedAt time.Time `json:"reversed_at"`
}

// InboundWireTransferListParams models an Increase API object.
type InboundWireTransferListParams struct {
	// Filter Inbound Wire Transfers to ones belonging to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter Inbound Wire Transfers to ones belonging to the specified Account
	// Number.
	AccountNumberID *string                                 `json:"account_number_id,omitempty"`
	CreatedAt       *InboundWireTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit  *int64                               `json:"limit,omitempty"`
	Status *InboundWireTransferListParamsStatus `json:"status,omitempty"`
	// Filter Inbound Wire Transfers to ones belonging to the specified Wire
	// Drawdown
	// Request.
	WireDrawdownRequestID *string `json:"wire_drawdown_request_id,omitempty"`
}

// InboundWireTransferListParamsCreatedAt models an Increase API object.
type InboundWireTransferListParamsCreatedAt struct {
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

// InboundWireTransferListParamsStatus models an Increase API object.
type InboundWireTransferListParamsStatus struct {
	// Filter Inbound Wire Transfers to those with the specified status. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []InboundWireTransferListParamsStatusIn `json:"in,omitempty"`
}

// InboundWireTransferReverseParams models an Increase API object.
type InboundWireTransferReverseParams struct {
	// Reason for the reversal.
	Reason InboundWireTransferReverseParamsReason `json:"reason"`
}

// InboundWireTransferReversalReason the reason for the reversal.
type InboundWireTransferReversalReason string

const (
	InboundWireTransferReversalReasonDuplicate            InboundWireTransferReversalReason = "duplicate"
	InboundWireTransferReversalReasonCreditorRequest      InboundWireTransferReversalReason = "creditor_request"
	InboundWireTransferReversalReasonTransactionForbidden InboundWireTransferReversalReason = "transaction_forbidden"
)

// IsKnown reports whether InboundWireTransferReversalReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundWireTransferReversalReason) IsKnown() bool {
	switch r {
	case InboundWireTransferReversalReasonDuplicate, InboundWireTransferReversalReasonCreditorRequest, InboundWireTransferReversalReasonTransactionForbidden:
		return true
	}
	return false
}

// InboundWireTransferStatus the status of the transfer.
type InboundWireTransferStatus string

const (
	InboundWireTransferStatusPending  InboundWireTransferStatus = "pending"
	InboundWireTransferStatusAccepted InboundWireTransferStatus = "accepted"
	InboundWireTransferStatusDeclined InboundWireTransferStatus = "declined"
	InboundWireTransferStatusReversed InboundWireTransferStatus = "reversed"
)

// IsKnown reports whether InboundWireTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundWireTransferStatus) IsKnown() bool {
	switch r {
	case InboundWireTransferStatusPending, InboundWireTransferStatusAccepted, InboundWireTransferStatusDeclined, InboundWireTransferStatusReversed:
		return true
	}
	return false
}

// InboundWireTransferType A constant representing the object's type. For this
// resource it will always be
// `inbound_wire_transfer`.
type InboundWireTransferType string

const (
	InboundWireTransferTypeInboundWireTransfer InboundWireTransferType = "inbound_wire_transfer"
)

// IsKnown reports whether InboundWireTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundWireTransferType) IsKnown() bool {
	return r == InboundWireTransferTypeInboundWireTransfer
}

// InboundWireTransferListParamsStatusIn models an Increase API object.
type InboundWireTransferListParamsStatusIn string

const (
	InboundWireTransferListParamsStatusInPending  InboundWireTransferListParamsStatusIn = "pending"
	InboundWireTransferListParamsStatusInAccepted InboundWireTransferListParamsStatusIn = "accepted"
	InboundWireTransferListParamsStatusInDeclined InboundWireTransferListParamsStatusIn = "declined"
	InboundWireTransferListParamsStatusInReversed InboundWireTransferListParamsStatusIn = "reversed"
)

// IsKnown reports whether InboundWireTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundWireTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case InboundWireTransferListParamsStatusInPending, InboundWireTransferListParamsStatusInAccepted, InboundWireTransferListParamsStatusInDeclined, InboundWireTransferListParamsStatusInReversed:
		return true
	}
	return false
}

// InboundWireTransferReverseParamsReason reason for the reversal.
type InboundWireTransferReverseParamsReason string

const (
	InboundWireTransferReverseParamsReasonDuplicate            InboundWireTransferReverseParamsReason = "duplicate"
	InboundWireTransferReverseParamsReasonCreditorRequest      InboundWireTransferReverseParamsReason = "creditor_request"
	InboundWireTransferReverseParamsReasonTransactionForbidden InboundWireTransferReverseParamsReason = "transaction_forbidden"
)

// IsKnown reports whether InboundWireTransferReverseParamsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundWireTransferReverseParamsReason) IsKnown() bool {
	switch r {
	case InboundWireTransferReverseParamsReasonDuplicate, InboundWireTransferReverseParamsReasonCreditorRequest, InboundWireTransferReverseParamsReasonTransactionForbidden:
		return true
	}
	return false
}
