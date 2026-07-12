// This file models Increase API resources and requests for the
// InboundCheckDepositService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// InboundCheckDeposit inbound Check Deposits are records of third-parties
// attempting to deposit checks
// against your account.
type InboundCheckDeposit struct {
	// The deposit's identifier.
	ID string `json:"id"`
	// If the Inbound Check Deposit was accepted, the
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// this
	// took place.
	AcceptedAt *time.Time `json:"accepted_at"`
	// The Account the check is being deposited against.
	AccountID string `json:"account_id"`
	// The Account Number the check is being deposited against.
	AccountNumberID *string `json:"account_number_id"`
	// If the deposit or the return was adjusted by the sending institution, this
	// will
	// contain details of the adjustments.
	Adjustments []InboundCheckDepositAdjustment `json:"adjustments"`
	// The deposited amount in USD cents.
	Amount int64 `json:"amount"`
	// The ID for the File containing the image of the back of the check.
	BackImageFileID *string `json:"back_image_file_id"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// bank depositing this check. In some rare cases, this is not transmitted via
	// Check21 and the value will be null.
	BankOfFirstDepositRoutingNumber *string `json:"bank_of_first_deposit_routing_number"`
	// The check number printed on the check being deposited.
	CheckNumber *string `json:"check_number"`
	// If this deposit is for an existing Check Transfer, the identifier of that
	// Check
	// Transfer.
	CheckTransferID *string `json:"check_transfer_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the deposit was attempted.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the deposit.
	Currency InboundCheckDepositCurrency `json:"currency"`
	// If the Inbound Check Deposit was declined, the
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at which
	// this
	// took place.
	DeclinedAt *time.Time `json:"declined_at"`
	// If the deposit attempt has been rejected, the identifier of the Declined
	// Transaction object created as a result of the failed deposit.
	DeclinedTransactionID *string `json:"declined_transaction_id"`
	// If you requested a return of this deposit, this will contain details of the
	// return.
	DepositReturn *InboundCheckDepositDepositReturn `json:"deposit_return"`
	// The ID for the File containing the image of the front of the check.
	FrontImageFileID *string `json:"front_image_file_id"`
	// Whether the details on the check match the recipient name of the check
	// transfer.
	// This is an optional feature, contact sales to enable.
	PayeeNameAnalysis InboundCheckDepositPayeeNameAnalysis `json:"payee_name_analysis"`
	// The status of the Inbound Check Deposit.
	Status InboundCheckDepositStatus `json:"status"`
	// If the deposit attempt has been accepted, the identifier of the Transaction
	// object created as a result of the successful deposit.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_check_deposit`.
	Type InboundCheckDepositType `json:"type"`
}

// InboundCheckDepositAdjustment models an Increase API object.
type InboundCheckDepositAdjustment struct {
	// The time at which the return adjustment was received.
	AdjustedAt time.Time `json:"adjusted_at"`
	// The amount of the adjustment.
	Amount int64 `json:"amount"`
	// The reason for the adjustment.
	Reason InboundCheckDepositAdjustmentsReason `json:"reason"`
	// The id of the transaction for the adjustment.
	TransactionID string `json:"transaction_id"`
}

// InboundCheckDepositDepositReturn if you requested a return of this deposit,
// this will contain details of the
// return.
type InboundCheckDepositDepositReturn struct {
	// The reason the deposit was returned.
	Reason InboundCheckDepositDepositReturnReason `json:"reason"`
	// The time at which the deposit was returned.
	ReturnedAt time.Time `json:"returned_at"`
	// The id of the transaction for the returned deposit.
	TransactionID string `json:"transaction_id"`
}

// InboundCheckDepositListParams models an Increase API object.
type InboundCheckDepositListParams struct {
	// Filter Inbound Check Deposits to those belonging to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter Inbound Check Deposits to those belonging to the specified Check
	// Transfer.
	CheckTransferID *string                                 `json:"check_transfer_id,omitempty"`
	CreatedAt       *InboundCheckDepositListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// InboundCheckDepositListParamsCreatedAt models an Increase API object.
type InboundCheckDepositListParamsCreatedAt struct {
	// Return results after this [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	After *time.Time `json:"after,omitempty"`
	// Return results before this [ISO
	// 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	Before *time.Time `json:"before,omitempty"`
	// Return results on or after this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrAfter *time.Time `json:"on_or_after,omitempty"`
	// Return results on or before this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrBefore *time.Time `json:"on_or_before,omitempty"`
}

// InboundCheckDepositReturnParams models an Increase API object.
type InboundCheckDepositReturnParams struct {
	// The reason to return the Inbound Check Deposit.
	Reason InboundCheckDepositReturnParamsReason `json:"reason"`
}

// InboundCheckDepositAdjustmentsReason the reason for the adjustment.
type InboundCheckDepositAdjustmentsReason string

const (
	InboundCheckDepositAdjustmentsReasonLateReturn       InboundCheckDepositAdjustmentsReason = "late_return"
	InboundCheckDepositAdjustmentsReasonWrongPayeeCredit InboundCheckDepositAdjustmentsReason = "wrong_payee_credit"
)

// IsKnown reports whether InboundCheckDepositAdjustmentsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundCheckDepositAdjustmentsReason) IsKnown() bool {
	switch r {
	case InboundCheckDepositAdjustmentsReasonLateReturn, InboundCheckDepositAdjustmentsReasonWrongPayeeCredit:
		return true
	}
	return false
}

// InboundCheckDepositCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the deposit.
type InboundCheckDepositCurrency string

const (
	InboundCheckDepositCurrencyUsd InboundCheckDepositCurrency = "USD"
)

// IsKnown reports whether InboundCheckDepositCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundCheckDepositCurrency) IsKnown() bool {
	return r == InboundCheckDepositCurrencyUsd
}

// InboundCheckDepositDepositReturnReason the reason the deposit was returned.
type InboundCheckDepositDepositReturnReason string

const (
	InboundCheckDepositDepositReturnReasonAlteredOrFictitious  InboundCheckDepositDepositReturnReason = "altered_or_fictitious"
	InboundCheckDepositDepositReturnReasonNotAuthorized        InboundCheckDepositDepositReturnReason = "not_authorized"
	InboundCheckDepositDepositReturnReasonDuplicatePresentment InboundCheckDepositDepositReturnReason = "duplicate_presentment"
	InboundCheckDepositDepositReturnReasonEndorsementMissing   InboundCheckDepositDepositReturnReason = "endorsement_missing"
	InboundCheckDepositDepositReturnReasonEndorsementIrregular InboundCheckDepositDepositReturnReason = "endorsement_irregular"
	InboundCheckDepositDepositReturnReasonReferToMaker         InboundCheckDepositDepositReturnReason = "refer_to_maker"
)

// IsKnown reports whether InboundCheckDepositDepositReturnReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundCheckDepositDepositReturnReason) IsKnown() bool {
	switch r {
	case InboundCheckDepositDepositReturnReasonAlteredOrFictitious, InboundCheckDepositDepositReturnReasonNotAuthorized, InboundCheckDepositDepositReturnReasonDuplicatePresentment, InboundCheckDepositDepositReturnReasonEndorsementMissing, InboundCheckDepositDepositReturnReasonEndorsementIrregular, InboundCheckDepositDepositReturnReasonReferToMaker:
		return true
	}
	return false
}

// InboundCheckDepositPayeeNameAnalysis whether the details on the check match
// the recipient name of the check transfer.
// This is an optional feature, contact sales to enable.
type InboundCheckDepositPayeeNameAnalysis string

const (
	InboundCheckDepositPayeeNameAnalysisNameMatches  InboundCheckDepositPayeeNameAnalysis = "name_matches"
	InboundCheckDepositPayeeNameAnalysisDoesNotMatch InboundCheckDepositPayeeNameAnalysis = "does_not_match"
	InboundCheckDepositPayeeNameAnalysisNotEvaluated InboundCheckDepositPayeeNameAnalysis = "not_evaluated"
)

// IsKnown reports whether InboundCheckDepositPayeeNameAnalysis is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundCheckDepositPayeeNameAnalysis) IsKnown() bool {
	switch r {
	case InboundCheckDepositPayeeNameAnalysisNameMatches, InboundCheckDepositPayeeNameAnalysisDoesNotMatch, InboundCheckDepositPayeeNameAnalysisNotEvaluated:
		return true
	}
	return false
}

// InboundCheckDepositStatus the status of the Inbound Check Deposit.
type InboundCheckDepositStatus string

const (
	InboundCheckDepositStatusPending           InboundCheckDepositStatus = "pending"
	InboundCheckDepositStatusAccepted          InboundCheckDepositStatus = "accepted"
	InboundCheckDepositStatusDeclined          InboundCheckDepositStatus = "declined"
	InboundCheckDepositStatusReturned          InboundCheckDepositStatus = "returned"
	InboundCheckDepositStatusRequiresAttention InboundCheckDepositStatus = "requires_attention"
)

// IsKnown reports whether InboundCheckDepositStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundCheckDepositStatus) IsKnown() bool {
	switch r {
	case InboundCheckDepositStatusPending, InboundCheckDepositStatusAccepted, InboundCheckDepositStatusDeclined, InboundCheckDepositStatusReturned, InboundCheckDepositStatusRequiresAttention:
		return true
	}
	return false
}

// InboundCheckDepositType A constant representing the object's type. For this
// resource it will always be
// `inbound_check_deposit`.
type InboundCheckDepositType string

const (
	InboundCheckDepositTypeInboundCheckDeposit InboundCheckDepositType = "inbound_check_deposit"
)

// IsKnown reports whether InboundCheckDepositType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundCheckDepositType) IsKnown() bool {
	return r == InboundCheckDepositTypeInboundCheckDeposit
}

// InboundCheckDepositReturnParamsReason the reason to return the Inbound Check
// Deposit.
type InboundCheckDepositReturnParamsReason string

const (
	InboundCheckDepositReturnParamsReasonAlteredOrFictitious  InboundCheckDepositReturnParamsReason = "altered_or_fictitious"
	InboundCheckDepositReturnParamsReasonNotAuthorized        InboundCheckDepositReturnParamsReason = "not_authorized"
	InboundCheckDepositReturnParamsReasonDuplicatePresentment InboundCheckDepositReturnParamsReason = "duplicate_presentment"
	InboundCheckDepositReturnParamsReasonEndorsementMissing   InboundCheckDepositReturnParamsReason = "endorsement_missing"
	InboundCheckDepositReturnParamsReasonEndorsementIrregular InboundCheckDepositReturnParamsReason = "endorsement_irregular"
	InboundCheckDepositReturnParamsReasonReferToMaker         InboundCheckDepositReturnParamsReason = "refer_to_maker"
)

// IsKnown reports whether InboundCheckDepositReturnParamsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundCheckDepositReturnParamsReason) IsKnown() bool {
	switch r {
	case InboundCheckDepositReturnParamsReasonAlteredOrFictitious, InboundCheckDepositReturnParamsReasonNotAuthorized, InboundCheckDepositReturnParamsReasonDuplicatePresentment, InboundCheckDepositReturnParamsReasonEndorsementMissing, InboundCheckDepositReturnParamsReasonEndorsementIrregular, InboundCheckDepositReturnParamsReasonReferToMaker:
		return true
	}
	return false
}
