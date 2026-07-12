// This file models Increase API resources and requests for the
// SimulationInboundCheckDepositService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationInboundCheckDepositCreateParams models an Increase API object.
type SimulationInboundCheckDepositCreateParams struct {
	// The identifier of the Account Number the Inbound Check Deposit will be
	// against.
	AccountNumberID string `json:"account_number_id"`
	// The check amount in cents.
	Amount int64 `json:"amount"`
	// The check number on the check to be deposited.
	CheckNumber string `json:"check_number"`
	// Simulate the outcome of
	// [payee name
	// checking](https://increase.com/documentation/positive-pay#payee-name-mismatches).
	// Defaults to `not_evaluated`.
	PayeeNameAnalysis *SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis `json:"payee_name_analysis,omitempty"`
}

// SimulationInboundCheckDepositAdjustmentParams models an Increase API object.
type SimulationInboundCheckDepositAdjustmentParams struct {
	// The adjustment amount in cents. Defaults to the amount of the Inbound Check
	// Deposit.
	Amount *int64 `json:"amount,omitempty"`
	// The reason for the adjustment. Defaults to `wrong_payee_credit`.
	Reason *SimulationInboundCheckDepositAdjustmentParamsReason `json:"reason,omitempty"`
}

// SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis simulate the
// outcome of
// [payee name
// checking](https://increase.com/documentation/positive-pay#payee-name-mismatches).
// Defaults to `not_evaluated`.
type SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis string

const (
	SimulationInboundCheckDepositCreateParamsPayeeNameAnalysisNameMatches  SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis = "name_matches"
	SimulationInboundCheckDepositCreateParamsPayeeNameAnalysisDoesNotMatch SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis = "does_not_match"
	SimulationInboundCheckDepositCreateParamsPayeeNameAnalysisNotEvaluated SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis = "not_evaluated"
)

// IsKnown reports whether SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationInboundCheckDepositCreateParamsPayeeNameAnalysis) IsKnown() bool {
	switch r {
	case SimulationInboundCheckDepositCreateParamsPayeeNameAnalysisNameMatches, SimulationInboundCheckDepositCreateParamsPayeeNameAnalysisDoesNotMatch, SimulationInboundCheckDepositCreateParamsPayeeNameAnalysisNotEvaluated:
		return true
	}
	return false
}

// SimulationInboundCheckDepositAdjustmentParamsReason the reason for the
// adjustment. Defaults to `wrong_payee_credit`.
type SimulationInboundCheckDepositAdjustmentParamsReason string

const (
	SimulationInboundCheckDepositAdjustmentParamsReasonLateReturn        SimulationInboundCheckDepositAdjustmentParamsReason = "late_return"
	SimulationInboundCheckDepositAdjustmentParamsReasonWrongPayeeCredit  SimulationInboundCheckDepositAdjustmentParamsReason = "wrong_payee_credit"
	SimulationInboundCheckDepositAdjustmentParamsReasonAdjustedAmount    SimulationInboundCheckDepositAdjustmentParamsReason = "adjusted_amount"
	SimulationInboundCheckDepositAdjustmentParamsReasonNonConformingItem SimulationInboundCheckDepositAdjustmentParamsReason = "non_conforming_item"
	SimulationInboundCheckDepositAdjustmentParamsReasonPaid              SimulationInboundCheckDepositAdjustmentParamsReason = "paid"
)

// IsKnown reports whether SimulationInboundCheckDepositAdjustmentParamsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationInboundCheckDepositAdjustmentParamsReason) IsKnown() bool {
	switch r {
	case SimulationInboundCheckDepositAdjustmentParamsReasonLateReturn, SimulationInboundCheckDepositAdjustmentParamsReasonWrongPayeeCredit, SimulationInboundCheckDepositAdjustmentParamsReasonAdjustedAmount, SimulationInboundCheckDepositAdjustmentParamsReasonNonConformingItem, SimulationInboundCheckDepositAdjustmentParamsReasonPaid:
		return true
	}
	return false
}
