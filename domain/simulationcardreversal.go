// This file models Increase API resources and requests for the
// SimulationCardReversalService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardReversalCreateParams models an Increase API object.
type SimulationCardReversalCreateParams struct {
	// The identifier of the Card Payment to create a reversal on.
	CardPaymentID string `json:"card_payment_id"`
	// The amount of the reversal in minor units in the card authorization's
	// currency.
	// This defaults to the authorization amount.
	Amount *int64 `json:"amount,omitempty"`
}
