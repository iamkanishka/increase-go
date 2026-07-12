// This file models Increase API resources and requests for the
// SimulationInboundWireTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationInboundWireTransferCreateParams models an Increase API object.
type SimulationInboundWireTransferCreateParams struct {
	// The identifier of the Account Number the inbound Wire Transfer is for.
	AccountNumberID string `json:"account_number_id"`
	// The transfer amount in cents. Must be positive.
	Amount int64 `json:"amount"`
	// The sending bank will set creditor_address_line1 in production. You can
	// simulate
	// any value here.
	CreditorAddressLine1 *string `json:"creditor_address_line1,omitempty"`
	// The sending bank will set creditor_address_line2 in production. You can
	// simulate
	// any value here.
	CreditorAddressLine2 *string `json:"creditor_address_line2,omitempty"`
	// The sending bank will set creditor_address_line3 in production. You can
	// simulate
	// any value here.
	CreditorAddressLine3 *string `json:"creditor_address_line3,omitempty"`
	// The sending bank will set creditor_name in production. You can simulate any
	// value here.
	CreditorName *string `json:"creditor_name,omitempty"`
	// The sending bank will set debtor_address_line1 in production. You can
	// simulate
	// any value here.
	DebtorAddressLine1 *string `json:"debtor_address_line1,omitempty"`
	// The sending bank will set debtor_address_line2 in production. You can
	// simulate
	// any value here.
	DebtorAddressLine2 *string `json:"debtor_address_line2,omitempty"`
	// The sending bank will set debtor_address_line3 in production. You can
	// simulate
	// any value here.
	DebtorAddressLine3 *string `json:"debtor_address_line3,omitempty"`
	// The sending bank will set debtor_name in production. You can simulate any
	// value
	// here.
	DebtorName *string `json:"debtor_name,omitempty"`
	// The sending bank will set end_to_end_identification in production. You can
	// simulate any value here.
	EndToEndIdentification *string `json:"end_to_end_identification,omitempty"`
	// The sending bank will set instructing_agent_routing_number in production.
	// You
	// can simulate any value here.
	InstructingAgentRoutingNumber *string `json:"instructing_agent_routing_number,omitempty"`
	// The sending bank will set instruction_identification in production. You can
	// simulate any value here.
	InstructionIdentification *string `json:"instruction_identification,omitempty"`
	// The sending bank will set purpose in production. You can simulate any value
	// here.
	Purpose *string `json:"purpose,omitempty"`
	// The sending bank will set unique_end_to_end_transaction_reference in
	// production.
	// You can simulate any value here.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference,omitempty"`
	// The sending bank will set unstructured_remittance_information in production.
	// You
	// can simulate any value here.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information,omitempty"`
	// The identifier of a Wire Drawdown Request the inbound Wire Transfer is
	// fulfilling.
	WireDrawdownRequestID *string `json:"wire_drawdown_request_id,omitempty"`
}
