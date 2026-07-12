// This file models Increase API resources and requests for the
// SimulationCardFuelConfirmationService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardFuelConfirmationCreateParams models an Increase API object.
type SimulationCardFuelConfirmationCreateParams struct {
	// The amount of the fuel_confirmation in minor units in the card
	// authorization's
	// currency.
	Amount int64 `json:"amount"`
	// The identifier of the Card Payment to create a fuel_confirmation on.
	CardPaymentID string `json:"card_payment_id"`
}
