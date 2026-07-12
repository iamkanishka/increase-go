// This file models Increase API resources and requests for the
// SimulationCardRefundService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardRefundCreateParams models an Increase API object.
type SimulationCardRefundCreateParams struct {
	// The refund amount in cents. Pulled off the `pending_transaction` or the
	// `transaction` if not provided.
	Amount *int64 `json:"amount,omitempty"`
	// The identifier of the Pending Transaction for the refund authorization. If
	// this
	// is provided, `transaction` must not be provided as a refund with a refund
	// authorized can not be linked to a regular transaction.
	PendingTransactionID *string `json:"pending_transaction_id,omitempty"`
	// The identifier for the Transaction to refund. The Transaction's source must
	// have
	// a category of card_settlement.
	TransactionID *string `json:"transaction_id,omitempty"`
}
