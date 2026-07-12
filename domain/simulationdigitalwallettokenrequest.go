// This file models Increase API resources and requests for the
// SimulationDigitalWalletTokenRequestService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationDigitalWalletTokenRequestNewResponse the results of a Digital
// Wallet Token simulation.
type SimulationDigitalWalletTokenRequestNewResponse struct {
	// If the simulated tokenization attempt was declined, this field contains
	// details
	// as to why.
	DeclineReason *SimulationDigitalWalletTokenRequestNewResponseDeclineReason `json:"decline_reason"`
	// If the simulated tokenization attempt was accepted, this field contains the
	// id
	// of the Digital Wallet Token that was created.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_digital_wallet_token_request_simulation_result`.
	Type SimulationDigitalWalletTokenRequestNewResponseType `json:"type"`
}

// SimulationDigitalWalletTokenRequestCreateParams models an Increase API
// object.
type SimulationDigitalWalletTokenRequestCreateParams struct {
	// The identifier of the Card to be authorized.
	CardID string `json:"card_id"`
}

// SimulationDigitalWalletTokenRequestNewResponseDeclineReason if the simulated
// tokenization attempt was declined, this field contains details
// as to why.
type SimulationDigitalWalletTokenRequestNewResponseDeclineReason string

const (
	SimulationDigitalWalletTokenRequestNewResponseDeclineReasonCardNotActive                 SimulationDigitalWalletTokenRequestNewResponseDeclineReason = "card_not_active"
	SimulationDigitalWalletTokenRequestNewResponseDeclineReasonNoVerificationMethod          SimulationDigitalWalletTokenRequestNewResponseDeclineReason = "no_verification_method"
	SimulationDigitalWalletTokenRequestNewResponseDeclineReasonWebhookTimedOut               SimulationDigitalWalletTokenRequestNewResponseDeclineReason = "webhook_timed_out"
	SimulationDigitalWalletTokenRequestNewResponseDeclineReasonWebhookDeclined               SimulationDigitalWalletTokenRequestNewResponseDeclineReason = "webhook_declined"
	SimulationDigitalWalletTokenRequestNewResponseDeclineReasonIncorrectCardVerificationCode SimulationDigitalWalletTokenRequestNewResponseDeclineReason = "incorrect_card_verification_code"
	SimulationDigitalWalletTokenRequestNewResponseDeclineReasonDeclinedByTokenRequestor      SimulationDigitalWalletTokenRequestNewResponseDeclineReason = "declined_by_token_requestor"
)

// IsKnown reports whether SimulationDigitalWalletTokenRequestNewResponseDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationDigitalWalletTokenRequestNewResponseDeclineReason) IsKnown() bool {
	switch r {
	case SimulationDigitalWalletTokenRequestNewResponseDeclineReasonCardNotActive, SimulationDigitalWalletTokenRequestNewResponseDeclineReasonNoVerificationMethod, SimulationDigitalWalletTokenRequestNewResponseDeclineReasonWebhookTimedOut, SimulationDigitalWalletTokenRequestNewResponseDeclineReasonWebhookDeclined, SimulationDigitalWalletTokenRequestNewResponseDeclineReasonIncorrectCardVerificationCode, SimulationDigitalWalletTokenRequestNewResponseDeclineReasonDeclinedByTokenRequestor:
		return true
	}
	return false
}

// SimulationDigitalWalletTokenRequestNewResponseType A constant representing
// the object's type. For this resource it will always be
// `inbound_digital_wallet_token_request_simulation_result`.
type SimulationDigitalWalletTokenRequestNewResponseType string

const (
	SimulationDigitalWalletTokenRequestNewResponseTypeInboundDigitalWalletTokenRequestSimulationResult SimulationDigitalWalletTokenRequestNewResponseType = "inbound_digital_wallet_token_request_simulation_result"
)

// IsKnown reports whether SimulationDigitalWalletTokenRequestNewResponseType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationDigitalWalletTokenRequestNewResponseType) IsKnown() bool {
	return r == SimulationDigitalWalletTokenRequestNewResponseTypeInboundDigitalWalletTokenRequestSimulationResult
}
