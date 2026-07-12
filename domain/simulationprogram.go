// This file models Increase API resources and requests for the
// SimulationProgramService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationProgramCreateParams models an Increase API object.
type SimulationProgramCreateParams struct {
	// The name of the program being added.
	Name string `json:"name"`
	// The bank for the program's accounts, defaults to First Internet Bank.
	Bank *SimulationProgramCreateParamsBank `json:"bank,omitempty"`
	// The maximum extendable credit of the program being added.
	LendingMaximumExtendableCredit *int64 `json:"lending_maximum_extendable_credit,omitempty"`
	// The identifier of the Account the Program should be added to is for.
	ReserveAccountID *string `json:"reserve_account_id,omitempty"`
}

// SimulationProgramCreateParamsBank the bank for the program's accounts,
// defaults to First Internet Bank.
type SimulationProgramCreateParamsBank string

const (
	SimulationProgramCreateParamsBankCoreBank          SimulationProgramCreateParamsBank = "core_bank"
	SimulationProgramCreateParamsBankFirstInternetBank SimulationProgramCreateParamsBank = "first_internet_bank"
	SimulationProgramCreateParamsBankGrasshopperBank   SimulationProgramCreateParamsBank = "grasshopper_bank"
	SimulationProgramCreateParamsBankTwinCityBank      SimulationProgramCreateParamsBank = "twin_city_bank"
)

// IsKnown reports whether SimulationProgramCreateParamsBank is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationProgramCreateParamsBank) IsKnown() bool {
	switch r {
	case SimulationProgramCreateParamsBankCoreBank, SimulationProgramCreateParamsBankFirstInternetBank, SimulationProgramCreateParamsBankGrasshopperBank, SimulationProgramCreateParamsBankTwinCityBank:
		return true
	}
	return false
}
