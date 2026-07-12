// This file models Increase API resources and requests for the
// SimulationEntityService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationEntityUpdateValidationParams models an Increase API object.
type SimulationEntityUpdateValidationParams struct {
	// The validation issues to attach. If no issues are provided, the validation
	// status will be set to `valid`.
	Issues []SimulationEntityUpdateValidationParamsIssue `json:"issues"`
}

// SimulationEntityUpdateValidationParamsIssue models an Increase API object.
type SimulationEntityUpdateValidationParamsIssue struct {
	// The type of issue.
	Category SimulationEntityUpdateValidationParamsIssuesCategory `json:"category"`
}

// SimulationEntityUpdateValidationParamsIssuesCategory the type of issue.
type SimulationEntityUpdateValidationParamsIssuesCategory string

const (
	SimulationEntityUpdateValidationParamsIssuesCategoryEntityTaxIdentifier     SimulationEntityUpdateValidationParamsIssuesCategory = "entity_tax_identifier"
	SimulationEntityUpdateValidationParamsIssuesCategoryEntityAddress           SimulationEntityUpdateValidationParamsIssuesCategory = "entity_address"
	SimulationEntityUpdateValidationParamsIssuesCategoryBeneficialOwnerIdentity SimulationEntityUpdateValidationParamsIssuesCategory = "beneficial_owner_identity"
	SimulationEntityUpdateValidationParamsIssuesCategoryBeneficialOwnerAddress  SimulationEntityUpdateValidationParamsIssuesCategory = "beneficial_owner_address"
)

// IsKnown reports whether SimulationEntityUpdateValidationParamsIssuesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationEntityUpdateValidationParamsIssuesCategory) IsKnown() bool {
	switch r {
	case SimulationEntityUpdateValidationParamsIssuesCategoryEntityTaxIdentifier, SimulationEntityUpdateValidationParamsIssuesCategoryEntityAddress, SimulationEntityUpdateValidationParamsIssuesCategoryBeneficialOwnerIdentity, SimulationEntityUpdateValidationParamsIssuesCategoryBeneficialOwnerAddress:
		return true
	}
	return false
}
