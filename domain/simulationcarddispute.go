// This file models Increase API resources and requests for the
// SimulationCardDisputeService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// SimulationCardDisputeActionParams models an Increase API object.
type SimulationCardDisputeActionParams struct {
	// The network of the Card Dispute. Details specific to the network are
	// required
	// under the sub-object with the same identifier as the network.
	Network SimulationCardDisputeActionParamsNetwork `json:"network"`
	// The Visa-specific parameters for the taking action on the dispute. Required
	// if
	// and only if `network` is `visa`.
	Visa *SimulationCardDisputeActionParamsVisa `json:"visa,omitempty"`
}

// SimulationCardDisputeActionParamsVisa the Visa-specific parameters for the
// taking action on the dispute. Required if
// and only if `network` is `visa`.
type SimulationCardDisputeActionParamsVisa struct {
	// The action to take. Details specific to the action are required under the
	// sub-object with the same identifier as the action.
	Action SimulationCardDisputeActionParamsVisaAction `json:"action"`
	// The parameters for accepting the chargeback. Required if and only if
	// `action` is
	// `accept_chargeback`.
	AcceptChargeback *SimulationCardDisputeActionParamsVisaAcceptChargeback `json:"accept_chargeback,omitempty"`
	// The parameters for accepting the user submission. Required if and only if
	// `action` is `accept_user_submission`.
	AcceptUserSubmission *SimulationCardDisputeActionParamsVisaAcceptUserSubmission `json:"accept_user_submission,omitempty"`
	// The parameters for declining the prearbitration. Required if and only if
	// `action` is `decline_user_prearbitration`.
	DeclineUserPrearbitration *SimulationCardDisputeActionParamsVisaDeclineUserPrearbitration `json:"decline_user_prearbitration,omitempty"`
	// The parameters for receiving the prearbitration. Required if and only if
	// `action` is `receive_merchant_prearbitration`.
	ReceiveMerchantPrearbitration *SimulationCardDisputeActionParamsVisaReceiveMerchantPrearbitration `json:"receive_merchant_prearbitration,omitempty"`
	// The parameters for re-presenting the dispute. Required if and only if
	// `action`
	// is `represent`.
	Represent *SimulationCardDisputeActionParamsVisaRepresent `json:"represent,omitempty"`
	// The parameters for requesting further information from the user. Required if
	// and
	// only if `action` is `request_further_information`.
	RequestFurtherInformation *SimulationCardDisputeActionParamsVisaRequestFurtherInformation `json:"request_further_information,omitempty"`
	// The parameters for timing out the chargeback. Required if and only if
	// `action`
	// is `time_out_chargeback`.
	TimeOutChargeback *SimulationCardDisputeActionParamsVisaTimeOutChargeback `json:"time_out_chargeback,omitempty"`
	// The parameters for timing out the merchant prearbitration. Required if and
	// only
	// if `action` is `time_out_merchant_prearbitration`.
	TimeOutMerchantPrearbitration *SimulationCardDisputeActionParamsVisaTimeOutMerchantPrearbitration `json:"time_out_merchant_prearbitration,omitempty"`
	// The parameters for timing out the re-presentment. Required if and only if
	// `action` is `time_out_representment`.
	TimeOutRepresentment *SimulationCardDisputeActionParamsVisaTimeOutRepresentment `json:"time_out_representment,omitempty"`
	// The parameters for timing out the user prearbitration. Required if and only
	// if
	// `action` is `time_out_user_prearbitration`.
	TimeOutUserPrearbitration *SimulationCardDisputeActionParamsVisaTimeOutUserPrearbitration `json:"time_out_user_prearbitration,omitempty"`
}

// SimulationCardDisputeActionParamsVisaAcceptChargeback the parameters for
// accepting the chargeback. Required if and only if `action` is
// `accept_chargeback`.
type SimulationCardDisputeActionParamsVisaAcceptChargeback struct {
}

// SimulationCardDisputeActionParamsVisaAcceptUserSubmission the parameters for
// accepting the user submission. Required if and only if
// `action` is `accept_user_submission`.
type SimulationCardDisputeActionParamsVisaAcceptUserSubmission struct {
}

// SimulationCardDisputeActionParamsVisaDeclineUserPrearbitration the
// parameters for declining the prearbitration. Required if and only if
// `action` is `decline_user_prearbitration`.
type SimulationCardDisputeActionParamsVisaDeclineUserPrearbitration struct {
}

// SimulationCardDisputeActionParamsVisaReceiveMerchantPrearbitration the
// parameters for receiving the prearbitration. Required if and only if
// `action` is `receive_merchant_prearbitration`.
type SimulationCardDisputeActionParamsVisaReceiveMerchantPrearbitration struct {
}

// SimulationCardDisputeActionParamsVisaRepresent the parameters for
// re-presenting the dispute. Required if and only if `action`
// is `represent`.
type SimulationCardDisputeActionParamsVisaRepresent struct {
}

// SimulationCardDisputeActionParamsVisaRequestFurtherInformation the
// parameters for requesting further information from the user. Required if and
// only if `action` is `request_further_information`.
type SimulationCardDisputeActionParamsVisaRequestFurtherInformation struct {
	// The reason for requesting further information from the user.
	Reason string `json:"reason"`
}

// SimulationCardDisputeActionParamsVisaTimeOutChargeback the parameters for
// timing out the chargeback. Required if and only if `action`
// is `time_out_chargeback`.
type SimulationCardDisputeActionParamsVisaTimeOutChargeback struct {
}

// SimulationCardDisputeActionParamsVisaTimeOutMerchantPrearbitration the
// parameters for timing out the merchant prearbitration. Required if and only
// if `action` is `time_out_merchant_prearbitration`.
type SimulationCardDisputeActionParamsVisaTimeOutMerchantPrearbitration struct {
}

// SimulationCardDisputeActionParamsVisaTimeOutRepresentment the parameters for
// timing out the re-presentment. Required if and only if
// `action` is `time_out_representment`.
type SimulationCardDisputeActionParamsVisaTimeOutRepresentment struct {
}

// SimulationCardDisputeActionParamsVisaTimeOutUserPrearbitration the
// parameters for timing out the user prearbitration. Required if and only if
// `action` is `time_out_user_prearbitration`.
type SimulationCardDisputeActionParamsVisaTimeOutUserPrearbitration struct {
}

// SimulationCardDisputeActionParamsNetwork the network of the Card Dispute.
// Details specific to the network are required
// under the sub-object with the same identifier as the network.
type SimulationCardDisputeActionParamsNetwork string

const (
	SimulationCardDisputeActionParamsNetworkVisa SimulationCardDisputeActionParamsNetwork = "visa"
)

// IsKnown reports whether SimulationCardDisputeActionParamsNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardDisputeActionParamsNetwork) IsKnown() bool {
	return r == SimulationCardDisputeActionParamsNetworkVisa
}

// SimulationCardDisputeActionParamsVisaAction the action to take. Details
// specific to the action are required under the
// sub-object with the same identifier as the action.
type SimulationCardDisputeActionParamsVisaAction string

const (
	SimulationCardDisputeActionParamsVisaActionAcceptChargeback              SimulationCardDisputeActionParamsVisaAction = "accept_chargeback"
	SimulationCardDisputeActionParamsVisaActionAcceptUserSubmission          SimulationCardDisputeActionParamsVisaAction = "accept_user_submission"
	SimulationCardDisputeActionParamsVisaActionDeclineUserPrearbitration     SimulationCardDisputeActionParamsVisaAction = "decline_user_prearbitration"
	SimulationCardDisputeActionParamsVisaActionReceiveMerchantPrearbitration SimulationCardDisputeActionParamsVisaAction = "receive_merchant_prearbitration"
	SimulationCardDisputeActionParamsVisaActionRepresent                     SimulationCardDisputeActionParamsVisaAction = "represent"
	SimulationCardDisputeActionParamsVisaActionRequestFurtherInformation     SimulationCardDisputeActionParamsVisaAction = "request_further_information"
	SimulationCardDisputeActionParamsVisaActionTimeOutChargeback             SimulationCardDisputeActionParamsVisaAction = "time_out_chargeback"
	SimulationCardDisputeActionParamsVisaActionTimeOutMerchantPrearbitration SimulationCardDisputeActionParamsVisaAction = "time_out_merchant_prearbitration"
	SimulationCardDisputeActionParamsVisaActionTimeOutRepresentment          SimulationCardDisputeActionParamsVisaAction = "time_out_representment"
	SimulationCardDisputeActionParamsVisaActionTimeOutUserPrearbitration     SimulationCardDisputeActionParamsVisaAction = "time_out_user_prearbitration"
)

// IsKnown reports whether SimulationCardDisputeActionParamsVisaAction is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardDisputeActionParamsVisaAction) IsKnown() bool {
	switch r {
	case SimulationCardDisputeActionParamsVisaActionAcceptChargeback, SimulationCardDisputeActionParamsVisaActionAcceptUserSubmission, SimulationCardDisputeActionParamsVisaActionDeclineUserPrearbitration, SimulationCardDisputeActionParamsVisaActionReceiveMerchantPrearbitration, SimulationCardDisputeActionParamsVisaActionRepresent, SimulationCardDisputeActionParamsVisaActionRequestFurtherInformation, SimulationCardDisputeActionParamsVisaActionTimeOutChargeback, SimulationCardDisputeActionParamsVisaActionTimeOutMerchantPrearbitration, SimulationCardDisputeActionParamsVisaActionTimeOutRepresentment, SimulationCardDisputeActionParamsVisaActionTimeOutUserPrearbitration:
		return true
	}
	return false
}
