// This file models Increase API resources and requests for the
// SimulationCardIncrementService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardIncrementCreateParams models an Increase API object.
type SimulationCardIncrementCreateParams struct {
	// The amount of the increment in minor units in the card authorization's
	// currency.
	Amount int64 `json:"amount"`
	// The identifier of the Card Payment to create an increment on.
	CardPaymentID string `json:"card_payment_id"`
	// The identifier of the Event Subscription to use. If provided, will override
	// the
	// default real time event subscription. Because you can only create one real
	// time
	// decision event subscription, you can use this field to route events to any
	// specified event subscription for testing purposes.
	EventSubscriptionID *string `json:"event_subscription_id,omitempty"`
}
