// This file models Increase API resources and requests for the
// SimulationAccountStatementService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationAccountStatementCreateParams models an Increase API object.
type SimulationAccountStatementCreateParams struct {
	// The identifier of the Account the statement is for.
	AccountID string `json:"account_id"`
}
