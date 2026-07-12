// This file models Increase API resources and requests for the
// SimulationCardSettlementService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardSettlementCreateParams models an Increase API object.
type SimulationCardSettlementCreateParams struct {
	// The identifier of the Card to create a settlement on.
	CardID string `json:"card_id"`
	// The identifier of the Pending Transaction for the Card Authorization you
	// wish to
	// settle.
	PendingTransactionID string `json:"pending_transaction_id"`
	// The amount to be settled. This defaults to the amount of the Pending
	// Transaction
	// being settled.
	Amount *int64 `json:"amount,omitempty"`
}
