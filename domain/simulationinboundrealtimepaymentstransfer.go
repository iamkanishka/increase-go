// This file models Increase API resources and requests for the
// SimulationInboundRealTimePaymentsTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationInboundRealTimePaymentsTransferCreateParams models an Increase API
// object.
type SimulationInboundRealTimePaymentsTransferCreateParams struct {
	// The identifier of the Account Number the inbound Real-Time Payments Transfer
	// is
	// for.
	AccountNumberID string `json:"account_number_id"`
	// The transfer amount in USD cents. Must be positive.
	Amount int64 `json:"amount"`
	// The account number of the account that sent the transfer.
	DebtorAccountNumber *string `json:"debtor_account_number,omitempty"`
	// The name provided by the sender of the transfer.
	DebtorName *string `json:"debtor_name,omitempty"`
	// The routing number of the account that sent the transfer.
	DebtorRoutingNumber *string `json:"debtor_routing_number,omitempty"`
	// The identifier of a pending Request for Payment that this transfer will
	// fulfill.
	RequestForPaymentID *string `json:"request_for_payment_id,omitempty"`
	// Additional information included with the transfer.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information,omitempty"`
}
