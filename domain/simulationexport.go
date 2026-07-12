// This file models Increase API resources and requests for the
// SimulationExportService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationExportCreateParams models an Increase API object.
type SimulationExportCreateParams struct {
	// The type of Export to create.
	Category SimulationExportCreateParamsCategory `json:"category"`
	// Options for the created export. Required if `category` is equal to
	// `form_1099_int`.
	Form1099Int *SimulationExportCreateParamsForm1099Int `json:"form_1099_int,omitempty"`
}

// SimulationExportCreateParamsForm1099Int options for the created export.
// Required if `category` is equal to
// `form_1099_int`.
type SimulationExportCreateParamsForm1099Int struct {
	// The identifier of the Account the tax document is for.
	AccountID string `json:"account_id"`
}

// SimulationExportCreateParamsCategory the type of Export to create.
type SimulationExportCreateParamsCategory string

const (
	SimulationExportCreateParamsCategoryForm1099Int SimulationExportCreateParamsCategory = "form_1099_int"
)

// IsKnown reports whether SimulationExportCreateParamsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationExportCreateParamsCategory) IsKnown() bool {
	return r == SimulationExportCreateParamsCategoryForm1099Int
}
