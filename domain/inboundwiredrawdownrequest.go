// This file models Increase API resources and requests for the
// InboundWireDrawdownRequestService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// InboundWireDrawdownRequest inbound wire drawdown requests are requests from
// someone else to send them a
// wire. For more information, see our
// [Wire Drawdown Requests
// documentation](/documentation/wire-drawdown-requests).
type InboundWireDrawdownRequest struct {
	// The Wire drawdown request identifier.
	ID string `json:"id"`
	// The amount being requested in cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the inbound wire drawdown request was created.
	CreatedAt time.Time `json:"created_at"`
	// The creditor's account number.
	CreditorAccountNumber string `json:"creditor_account_number"`
	// A free-form address field set by the sender.
	CreditorAddressLine1 *string `json:"creditor_address_line1"`
	// A free-form address field set by the sender.
	CreditorAddressLine2 *string `json:"creditor_address_line2"`
	// A free-form address field set by the sender.
	CreditorAddressLine3 *string `json:"creditor_address_line3"`
	// A name set by the sender.
	CreditorName *string `json:"creditor_name"`
	// The creditor's routing number.
	CreditorRoutingNumber string `json:"creditor_routing_number"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the amount
	// being
	// requested. Will always be "USD".
	Currency string `json:"currency"`
	// A free-form address field set by the sender.
	DebtorAddressLine1 *string `json:"debtor_address_line1"`
	// A free-form address field set by the sender.
	DebtorAddressLine2 *string `json:"debtor_address_line2"`
	// A free-form address field set by the sender.
	DebtorAddressLine3 *string `json:"debtor_address_line3"`
	// A name set by the sender.
	DebtorName *string `json:"debtor_name"`
	// A free-form reference string set by the sender, to help identify the
	// drawdown
	// request.
	EndToEndIdentification *string `json:"end_to_end_identification"`
	// A unique identifier available to the originating and receiving banks,
	// commonly
	// abbreviated as IMAD. It is created when the wire is submitted to the Fedwire
	// service and is helpful when debugging wires with the originating bank.
	InputMessageAccountabilityData *string `json:"input_message_accountability_data"`
	// The sending bank's identifier for the drawdown request.
	InstructionIdentification *string `json:"instruction_identification"`
	// The Account Number from which the recipient of this request is being
	// requested
	// to send funds.
	RecipientAccountNumberID string `json:"recipient_account_number_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_wire_drawdown_request`.
	Type InboundWireDrawdownRequestType `json:"type"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the drawdown request.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference"`
	// A free-form message set by the sender.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information"`
}

// InboundWireDrawdownRequestListParams models an Increase API object.
type InboundWireDrawdownRequestListParams struct {
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// InboundWireDrawdownRequestType A constant representing the object's type.
// For this resource it will always be
// `inbound_wire_drawdown_request`.
type InboundWireDrawdownRequestType string

const (
	InboundWireDrawdownRequestTypeInboundWireDrawdownRequest InboundWireDrawdownRequestType = "inbound_wire_drawdown_request"
)

// IsKnown reports whether InboundWireDrawdownRequestType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundWireDrawdownRequestType) IsKnown() bool {
	return r == InboundWireDrawdownRequestTypeInboundWireDrawdownRequest
}
