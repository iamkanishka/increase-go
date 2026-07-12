// This file models Increase API resources and requests for the
// SimulationCheckDepositService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCheckDepositAdjustmentParams models an Increase API object.
type SimulationCheckDepositAdjustmentParams struct {
	// The adjustment amount in the minor unit of the Check Deposit's currency
	// (e.g.,
	// cents). A negative amount means that the funds are being clawed back by the
	// other bank and is a debit to your account. Defaults to the negative of the
	// Check
	// Deposit amount.
	Amount *int64 `json:"amount,omitempty"`
	// The reason for the adjustment. Defaults to `non_conforming_item`, which is
	// often
	// used for a low quality image that the recipient wasn't able to handle.
	Reason *SimulationCheckDepositAdjustmentParamsReason `json:"reason,omitempty"`
}

// SimulationCheckDepositSubmitParams models an Increase API object.
type SimulationCheckDepositSubmitParams struct {
	// If set, the simulation will use these values for the check's scanned MICR
	// data.
	// If not set, the simulation will use random values.
	Scan *SimulationCheckDepositSubmitParamsScan `json:"scan,omitempty"`
}

// SimulationCheckDepositSubmitParamsScan if set, the simulation will use these
// values for the check's scanned MICR data.
// If not set, the simulation will use random values.
type SimulationCheckDepositSubmitParamsScan struct {
	// The account number to be returned in the check deposit's scan data.
	AccountNumber string `json:"account_number"`
	// The routing number to be returned in the check deposit's scan data.
	RoutingNumber string `json:"routing_number"`
	// The auxiliary on-us data to be returned in the check deposit's scan data.
	// Auxiliary on-us is typically the check number for business checks.
	AuxiliaryOnUs *string `json:"auxiliary_on_us,omitempty"`
	// The serial number to be returned in the check deposit's scan data. Serial
	// number
	// is typically the check number for consumer checks.
	SerialNumber *string `json:"serial_number,omitempty"`
}

// SimulationCheckDepositAdjustmentParamsReason the reason for the adjustment.
// Defaults to `non_conforming_item`, which is often
// used for a low quality image that the recipient wasn't able to handle.
type SimulationCheckDepositAdjustmentParamsReason string

const (
	SimulationCheckDepositAdjustmentParamsReasonLateReturn        SimulationCheckDepositAdjustmentParamsReason = "late_return"
	SimulationCheckDepositAdjustmentParamsReasonWrongPayeeCredit  SimulationCheckDepositAdjustmentParamsReason = "wrong_payee_credit"
	SimulationCheckDepositAdjustmentParamsReasonAdjustedAmount    SimulationCheckDepositAdjustmentParamsReason = "adjusted_amount"
	SimulationCheckDepositAdjustmentParamsReasonNonConformingItem SimulationCheckDepositAdjustmentParamsReason = "non_conforming_item"
	SimulationCheckDepositAdjustmentParamsReasonPaid              SimulationCheckDepositAdjustmentParamsReason = "paid"
)

// IsKnown reports whether SimulationCheckDepositAdjustmentParamsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCheckDepositAdjustmentParamsReason) IsKnown() bool {
	switch r {
	case SimulationCheckDepositAdjustmentParamsReasonLateReturn, SimulationCheckDepositAdjustmentParamsReasonWrongPayeeCredit, SimulationCheckDepositAdjustmentParamsReasonAdjustedAmount, SimulationCheckDepositAdjustmentParamsReasonNonConformingItem, SimulationCheckDepositAdjustmentParamsReasonPaid:
		return true
	}
	return false
}
