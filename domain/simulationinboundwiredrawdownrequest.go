// This file models Increase API resources and requests for the
// SimulationInboundWireDrawdownRequestService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationInboundWireDrawdownRequestCreateParams models an Increase API
// object.
type SimulationInboundWireDrawdownRequestCreateParams struct {
	// The amount being requested in cents.
	Amount int64 `json:"amount"`
	// The creditor's account number.
	CreditorAccountNumber string `json:"creditor_account_number"`
	// The creditor's routing number.
	CreditorRoutingNumber string `json:"creditor_routing_number"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the amount
	// being
	// requested. Will always be "USD".
	Currency string `json:"currency"`
	// The Account Number to which the recipient of this request is being requested
	// to
	// send funds from.
	RecipientAccountNumberID string `json:"recipient_account_number_id"`
	// A free-form address field set by the sender representing the first line of
	// the
	// creditor's address.
	CreditorAddressLine1 *string `json:"creditor_address_line1,omitempty"`
	// A free-form address field set by the sender representing the second line of
	// the
	// creditor's address.
	CreditorAddressLine2 *string `json:"creditor_address_line2,omitempty"`
	// A free-form address field set by the sender representing the third line of
	// the
	// creditor's address.
	CreditorAddressLine3 *string `json:"creditor_address_line3,omitempty"`
	// A free-form name field set by the sender representing the creditor's name.
	CreditorName *string `json:"creditor_name,omitempty"`
	// The debtor's account number.
	DebtorAccountNumber *string `json:"debtor_account_number,omitempty"`
	// A free-form address field set by the sender representing the first line of
	// the
	// debtor's address.
	DebtorAddressLine1 *string `json:"debtor_address_line1,omitempty"`
	// A free-form address field set by the sender representing the second line of
	// the
	// debtor's address.
	DebtorAddressLine2 *string `json:"debtor_address_line2,omitempty"`
	// A free-form address field set by the sender.
	DebtorAddressLine3 *string `json:"debtor_address_line3,omitempty"`
	// A free-form name field set by the sender representing the debtor's name.
	DebtorName *string `json:"debtor_name,omitempty"`
	// The debtor's routing number.
	DebtorRoutingNumber *string `json:"debtor_routing_number,omitempty"`
	// A free-form reference string set by the sender, to help identify the
	// transfer.
	EndToEndIdentification *string `json:"end_to_end_identification,omitempty"`
	// The sending bank's identifier for the wire transfer.
	InstructionIdentification *string `json:"instruction_identification,omitempty"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the transfer.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference,omitempty"`
	// A free-form message set by the sender.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information,omitempty"`
}
