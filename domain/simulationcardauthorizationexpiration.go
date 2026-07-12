// This file models Increase API resources and requests for the
// SimulationCardAuthorizationExpirationService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardAuthorizationExpirationCreateParams models an Increase API
// object.
type SimulationCardAuthorizationExpirationCreateParams struct {
	// The identifier of the Card Payment to expire.
	CardPaymentID string `json:"card_payment_id"`
}
