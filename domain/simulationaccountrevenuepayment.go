// This file models Increase API resources and requests for the
// SimulationAccountRevenuePaymentService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// SimulationAccountRevenuePaymentCreateParams models an Increase API object.
type SimulationAccountRevenuePaymentCreateParams struct {
	// The identifier of the Account the Account Revenue Payment should be paid to.
	AccountID string `json:"account_id"`
	// The account revenue amount in cents. Must be positive.
	Amount int64 `json:"amount"`
	// The identifier of the Account the account revenue accrued on. Defaults to
	// `account_id`.
	AccruedOnAccountID *string `json:"accrued_on_account_id,omitempty"`
	// The end of the account revenue period. If not provided, defaults to the
	// current
	// time.
	PeriodEnd *time.Time `json:"period_end,omitempty"`
	// The start of the account revenue period. If not provided, defaults to the
	// current time.
	PeriodStart *time.Time `json:"period_start,omitempty"`
}
