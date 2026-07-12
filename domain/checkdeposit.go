// This file models Increase API resources and requests for the
// CheckDepositService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CheckDeposit check Deposits allow you to deposit images of paper checks into
// your account.
type CheckDeposit struct {
	// The deposit's identifier.
	ID string `json:"id"`
	// The Account the check was deposited into.
	AccountID string `json:"account_id"`
	// The deposited amount in USD cents.
	Amount int64 `json:"amount"`
	// The ID for the File containing the image of the back of the check.
	BackImageFileID *string `json:"back_image_file_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// Once your deposit is successfully parsed and accepted by Increase, this will
	// contain details of the parsed check.
	DepositAcceptance *CheckDepositDepositAcceptance `json:"deposit_acceptance"`
	// If the deposit or the return was adjusted by the receiving institution, this
	// will contain details of the adjustments.
	DepositAdjustments []CheckDepositDepositAdjustment `json:"deposit_adjustments"`
	// If your deposit is rejected by Increase, this will contain details as to why
	// it
	// was rejected.
	DepositRejection *CheckDepositDepositRejection `json:"deposit_rejection"`
	// If your deposit is returned, this will contain details as to why it was
	// returned.
	DepositReturn *CheckDepositDepositReturn `json:"deposit_return"`
	// After the check is parsed, it is submitted to the Check21 network for
	// processing. This will contain details of the submission.
	DepositSubmission *CheckDepositDepositSubmission `json:"deposit_submission"`
	// The description of the Check Deposit, for display purposes only.
	Description *string `json:"description"`
	// The ID for the File containing the image of the front of the check.
	FrontImageFileID string `json:"front_image_file_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// Increase will sometimes hold the funds for Check Deposits. If funds are
	// held,
	// this sub-object will contain details of the hold.
	InboundFundsHold *CheckDepositInboundFundsHold `json:"inbound_funds_hold"`
	// If the Check Deposit was the result of an Inbound Mail Item, this will
	// contain
	// the identifier of the Inbound Mail Item.
	InboundMailItemID *string `json:"inbound_mail_item_id"`
	// If the Check Deposit was the result of an Inbound Mail Item routed to a
	// Lockbox
	// Recipient, this will contain the identifier of the Lockbox Recipient that
	// received it.
	LockboxRecipientID *string `json:"lockbox_recipient_id"`
	// The status of the Check Deposit.
	Status CheckDepositStatus `json:"status"`
	// The ID for the Transaction created by the deposit.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `check_deposit`.
	Type CheckDepositType `json:"type"`
}

// CheckDepositDepositAcceptance once your deposit is successfully parsed and
// accepted by Increase, this will
// contain details of the parsed check.
type CheckDepositDepositAcceptance struct {
	// The account number printed on the check. This is an account at the bank that
	// issued the check.
	AccountNumber string `json:"account_number"`
	// The amount to be deposited in the minor unit of the transaction's currency.
	// For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// An additional line of metadata printed on the check. This typically includes
	// the
	// check number for business checks.
	AuxiliaryOnUs *string `json:"auxiliary_on_us"`
	// The ID of the Check Deposit that was accepted.
	CheckDepositID string `json:"check_deposit_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CheckDepositDepositAcceptanceCurrency `json:"currency"`
	// The routing number printed on the check. This is a routing number for the
	// bank
	// that issued the check.
	RoutingNumber string `json:"routing_number"`
	// The check serial number, if present, for consumer checks. For business
	// checks,
	// the serial number is usually in the `auxiliary_on_us` field.
	SerialNumber *string `json:"serial_number"`
}

// CheckDepositDepositAdjustment models an Increase API object.
type CheckDepositDepositAdjustment struct {
	// The time at which the adjustment was received.
	AdjustedAt time.Time `json:"adjusted_at"`
	// The amount of the adjustment.
	Amount int64 `json:"amount"`
	// The reason for the adjustment.
	Reason CheckDepositDepositAdjustmentsReason `json:"reason"`
	// The id of the transaction for the adjustment.
	TransactionID string `json:"transaction_id"`
}

// CheckDepositDepositRejection if your deposit is rejected by Increase, this
// will contain details as to why it
// was rejected.
type CheckDepositDepositRejection struct {
	// The rejected amount in the minor unit of check's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The identifier of the Check Deposit that was rejected.
	CheckDepositID string `json:"check_deposit_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
	// currency.
	Currency CheckDepositDepositRejectionCurrency `json:"currency"`
	// The identifier of the associated declined transaction.
	DeclinedTransactionID string `json:"declined_transaction_id"`
	// Why the check deposit was rejected.
	Reason CheckDepositDepositRejectionReason `json:"reason"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the check deposit was rejected.
	RejectedAt time.Time `json:"rejected_at"`
}

// CheckDepositDepositReturn if your deposit is returned, this will contain
// details as to why it was
// returned.
type CheckDepositDepositReturn struct {
	// The returned amount in USD cents.
	Amount int64 `json:"amount"`
	// The identifier of the Check Deposit that was returned.
	CheckDepositID string `json:"check_deposit_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CheckDepositDepositReturnCurrency `json:"currency"`
	// Why this check was returned by the bank holding the account it was drawn
	// against.
	ReturnReason CheckDepositDepositReturnReturnReason `json:"return_reason"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the check deposit was returned.
	ReturnedAt time.Time `json:"returned_at"`
	// The identifier of the transaction that reversed the original check deposit
	// transaction.
	TransactionID string `json:"transaction_id"`
}

// CheckDepositDepositSubmission after the check is parsed, it is submitted to
// the Check21 network for
// processing. This will contain details of the submission.
type CheckDepositDepositSubmission struct {
	// The ID for the File containing the check back image that was submitted to
	// the
	// Check21 network.
	BackFileID string `json:"back_file_id"`
	// The ID for the File containing the check front image that was submitted to
	// the
	// Check21 network.
	FrontFileID string `json:"front_file_id"`
	// When the check deposit was submitted to the Check21 network for processing.
	// During business days, this happens within a few hours of the check being
	// accepted by Increase.
	SubmittedAt time.Time `json:"submitted_at"`
}

// CheckDepositInboundFundsHold increase will sometimes hold the funds for
// Check Deposits. If funds are held,
// this sub-object will contain details of the hold.
type CheckDepositInboundFundsHold struct {
	// The held amount in the minor unit of the account's currency. For dollars,
	// for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// When the hold will be released automatically. Certain conditions may cause
	// it to
	// be released before this time.
	AutomaticallyReleasesAt time.Time `json:"automatically_releases_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// hold
	// was created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the hold's
	// currency.
	Currency CheckDepositInboundFundsHoldCurrency `json:"currency"`
	// The ID of the Transaction for which funds were held.
	HeldTransactionID *string `json:"held_transaction_id"`
	// The ID of the Pending Transaction representing the held funds.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// When the hold was released (if it has been released).
	ReleasedAt *time.Time `json:"released_at"`
	// The status of the hold.
	Status CheckDepositInboundFundsHoldStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_funds_hold`.
	Type CheckDepositInboundFundsHoldType `json:"type"`
}

// CheckDepositCreateParams models an Increase API object.
type CheckDepositCreateParams struct {
	// The identifier for the Account to deposit the check in.
	AccountID string `json:"account_id"`
	// The deposit amount in USD cents.
	Amount int64 `json:"amount"`
	// The File containing the check's back image.
	BackImageFileID string `json:"back_image_file_id"`
	// The File containing the check's front image.
	FrontImageFileID string `json:"front_image_file_id"`
	// The description you choose to give the Check Deposit, for display purposes
	// only.
	Description *string `json:"description,omitempty"`
}

// CheckDepositListParams models an Increase API object.
type CheckDepositListParams struct {
	// Filter Check Deposits to those belonging to the specified Account.
	AccountID *string                          `json:"account_id,omitempty"`
	CreatedAt *CheckDepositListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that
	// a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// CheckDepositListParamsCreatedAt models an Increase API object.
type CheckDepositListParamsCreatedAt struct {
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

// CheckDepositDepositAcceptanceCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CheckDepositDepositAcceptanceCurrency string

const (
	CheckDepositDepositAcceptanceCurrencyUsd CheckDepositDepositAcceptanceCurrency = "USD"
)

// IsKnown reports whether CheckDepositDepositAcceptanceCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositDepositAcceptanceCurrency) IsKnown() bool {
	return r == CheckDepositDepositAcceptanceCurrencyUsd
}

// CheckDepositDepositAdjustmentsReason the reason for the adjustment.
type CheckDepositDepositAdjustmentsReason string

const (
	CheckDepositDepositAdjustmentsReasonAdjustedAmount    CheckDepositDepositAdjustmentsReason = "adjusted_amount"
	CheckDepositDepositAdjustmentsReasonNonConformingItem CheckDepositDepositAdjustmentsReason = "non_conforming_item"
	CheckDepositDepositAdjustmentsReasonPaid              CheckDepositDepositAdjustmentsReason = "paid"
)

// IsKnown reports whether CheckDepositDepositAdjustmentsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositDepositAdjustmentsReason) IsKnown() bool {
	switch r {
	case CheckDepositDepositAdjustmentsReasonAdjustedAmount, CheckDepositDepositAdjustmentsReasonNonConformingItem, CheckDepositDepositAdjustmentsReasonPaid:
		return true
	}
	return false
}

// CheckDepositDepositRejectionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
// currency.
type CheckDepositDepositRejectionCurrency string

const (
	CheckDepositDepositRejectionCurrencyUsd CheckDepositDepositRejectionCurrency = "USD"
)

// IsKnown reports whether CheckDepositDepositRejectionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositDepositRejectionCurrency) IsKnown() bool {
	return r == CheckDepositDepositRejectionCurrencyUsd
}

// CheckDepositDepositRejectionReason why the check deposit was rejected.
type CheckDepositDepositRejectionReason string

const (
	CheckDepositDepositRejectionReasonIncompleteImage             CheckDepositDepositRejectionReason = "incomplete_image"
	CheckDepositDepositRejectionReasonDuplicate                   CheckDepositDepositRejectionReason = "duplicate"
	CheckDepositDepositRejectionReasonPoorImageQuality            CheckDepositDepositRejectionReason = "poor_image_quality"
	CheckDepositDepositRejectionReasonIncorrectAmount             CheckDepositDepositRejectionReason = "incorrect_amount"
	CheckDepositDepositRejectionReasonIncorrectRecipient          CheckDepositDepositRejectionReason = "incorrect_recipient"
	CheckDepositDepositRejectionReasonNotEligibleForMobileDeposit CheckDepositDepositRejectionReason = "not_eligible_for_mobile_deposit"
	CheckDepositDepositRejectionReasonMissingRequiredDataElements CheckDepositDepositRejectionReason = "missing_required_data_elements"
	CheckDepositDepositRejectionReasonSuspectedFraud              CheckDepositDepositRejectionReason = "suspected_fraud"
	CheckDepositDepositRejectionReasonDepositWindowExpired        CheckDepositDepositRejectionReason = "deposit_window_expired"
	CheckDepositDepositRejectionReasonRequestedByUser             CheckDepositDepositRejectionReason = "requested_by_user"
	CheckDepositDepositRejectionReasonInternational               CheckDepositDepositRejectionReason = "international"
	CheckDepositDepositRejectionReasonUnknown                     CheckDepositDepositRejectionReason = "unknown"
)

// IsKnown reports whether CheckDepositDepositRejectionReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositDepositRejectionReason) IsKnown() bool {
	switch r {
	case CheckDepositDepositRejectionReasonIncompleteImage, CheckDepositDepositRejectionReasonDuplicate, CheckDepositDepositRejectionReasonPoorImageQuality, CheckDepositDepositRejectionReasonIncorrectAmount, CheckDepositDepositRejectionReasonIncorrectRecipient, CheckDepositDepositRejectionReasonNotEligibleForMobileDeposit, CheckDepositDepositRejectionReasonMissingRequiredDataElements, CheckDepositDepositRejectionReasonSuspectedFraud, CheckDepositDepositRejectionReasonDepositWindowExpired, CheckDepositDepositRejectionReasonRequestedByUser, CheckDepositDepositRejectionReasonInternational, CheckDepositDepositRejectionReasonUnknown:
		return true
	}
	return false
}

// CheckDepositDepositReturnCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CheckDepositDepositReturnCurrency string

const (
	CheckDepositDepositReturnCurrencyUsd CheckDepositDepositReturnCurrency = "USD"
)

// IsKnown reports whether CheckDepositDepositReturnCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositDepositReturnCurrency) IsKnown() bool {
	return r == CheckDepositDepositReturnCurrencyUsd
}

// CheckDepositDepositReturnReturnReason why this check was returned by the
// bank holding the account it was drawn
// against.
type CheckDepositDepositReturnReturnReason string

const (
	CheckDepositDepositReturnReturnReasonACHConversionNotSupported CheckDepositDepositReturnReturnReason = "ach_conversion_not_supported"
	CheckDepositDepositReturnReturnReasonClosedAccount             CheckDepositDepositReturnReturnReason = "closed_account"
	CheckDepositDepositReturnReturnReasonDuplicateSubmission       CheckDepositDepositReturnReturnReason = "duplicate_submission"
	CheckDepositDepositReturnReturnReasonInsufficientFunds         CheckDepositDepositReturnReturnReason = "insufficient_funds"
	CheckDepositDepositReturnReturnReasonNoAccount                 CheckDepositDepositReturnReturnReason = "no_account"
	CheckDepositDepositReturnReturnReasonNotAuthorized             CheckDepositDepositReturnReturnReason = "not_authorized"
	CheckDepositDepositReturnReturnReasonStaleDated                CheckDepositDepositReturnReturnReason = "stale_dated"
	CheckDepositDepositReturnReturnReasonStopPayment               CheckDepositDepositReturnReturnReason = "stop_payment"
	CheckDepositDepositReturnReturnReasonUnknownReason             CheckDepositDepositReturnReturnReason = "unknown_reason"
	CheckDepositDepositReturnReturnReasonUnmatchedDetails          CheckDepositDepositReturnReturnReason = "unmatched_details"
	CheckDepositDepositReturnReturnReasonUnreadableImage           CheckDepositDepositReturnReturnReason = "unreadable_image"
	CheckDepositDepositReturnReturnReasonEndorsementIrregular      CheckDepositDepositReturnReturnReason = "endorsement_irregular"
	CheckDepositDepositReturnReturnReasonAlteredOrFictitiousItem   CheckDepositDepositReturnReturnReason = "altered_or_fictitious_item"
	CheckDepositDepositReturnReturnReasonFrozenOrBlockedAccount    CheckDepositDepositReturnReturnReason = "frozen_or_blocked_account"
	CheckDepositDepositReturnReturnReasonPostDated                 CheckDepositDepositReturnReturnReason = "post_dated"
	CheckDepositDepositReturnReturnReasonEndorsementMissing        CheckDepositDepositReturnReturnReason = "endorsement_missing"
	CheckDepositDepositReturnReturnReasonSignatureMissing          CheckDepositDepositReturnReturnReason = "signature_missing"
	CheckDepositDepositReturnReturnReasonStopPaymentSuspect        CheckDepositDepositReturnReturnReason = "stop_payment_suspect"
	CheckDepositDepositReturnReturnReasonUnusableImage             CheckDepositDepositReturnReturnReason = "unusable_image"
	CheckDepositDepositReturnReturnReasonImageFailsSecurityCheck   CheckDepositDepositReturnReturnReason = "image_fails_security_check"
	CheckDepositDepositReturnReturnReasonCannotDetermineAmount     CheckDepositDepositReturnReturnReason = "cannot_determine_amount"
	CheckDepositDepositReturnReturnReasonSignatureIrregular        CheckDepositDepositReturnReturnReason = "signature_irregular"
	CheckDepositDepositReturnReturnReasonNonCashItem               CheckDepositDepositReturnReturnReason = "non_cash_item"
	CheckDepositDepositReturnReturnReasonUnableToProcess           CheckDepositDepositReturnReturnReason = "unable_to_process"
	CheckDepositDepositReturnReturnReasonItemExceedsDollarLimit    CheckDepositDepositReturnReturnReason = "item_exceeds_dollar_limit"
	CheckDepositDepositReturnReturnReasonBranchOrAccountSold       CheckDepositDepositReturnReturnReason = "branch_or_account_sold"
)

// IsKnown reports whether CheckDepositDepositReturnReturnReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositDepositReturnReturnReason) IsKnown() bool {
	switch r {
	case CheckDepositDepositReturnReturnReasonACHConversionNotSupported, CheckDepositDepositReturnReturnReasonClosedAccount, CheckDepositDepositReturnReturnReasonDuplicateSubmission, CheckDepositDepositReturnReturnReasonInsufficientFunds, CheckDepositDepositReturnReturnReasonNoAccount, CheckDepositDepositReturnReturnReasonNotAuthorized, CheckDepositDepositReturnReturnReasonStaleDated, CheckDepositDepositReturnReturnReasonStopPayment, CheckDepositDepositReturnReturnReasonUnknownReason, CheckDepositDepositReturnReturnReasonUnmatchedDetails, CheckDepositDepositReturnReturnReasonUnreadableImage, CheckDepositDepositReturnReturnReasonEndorsementIrregular, CheckDepositDepositReturnReturnReasonAlteredOrFictitiousItem, CheckDepositDepositReturnReturnReasonFrozenOrBlockedAccount, CheckDepositDepositReturnReturnReasonPostDated, CheckDepositDepositReturnReturnReasonEndorsementMissing, CheckDepositDepositReturnReturnReasonSignatureMissing, CheckDepositDepositReturnReturnReasonStopPaymentSuspect, CheckDepositDepositReturnReturnReasonUnusableImage, CheckDepositDepositReturnReturnReasonImageFailsSecurityCheck, CheckDepositDepositReturnReturnReasonCannotDetermineAmount, CheckDepositDepositReturnReturnReasonSignatureIrregular, CheckDepositDepositReturnReturnReasonNonCashItem, CheckDepositDepositReturnReturnReasonUnableToProcess, CheckDepositDepositReturnReturnReasonItemExceedsDollarLimit, CheckDepositDepositReturnReturnReasonBranchOrAccountSold:
		return true
	}
	return false
}

// CheckDepositInboundFundsHoldCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the hold's
// currency.
type CheckDepositInboundFundsHoldCurrency string

const (
	CheckDepositInboundFundsHoldCurrencyUsd CheckDepositInboundFundsHoldCurrency = "USD"
)

// IsKnown reports whether CheckDepositInboundFundsHoldCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositInboundFundsHoldCurrency) IsKnown() bool {
	return r == CheckDepositInboundFundsHoldCurrencyUsd
}

// CheckDepositInboundFundsHoldStatus the status of the hold.
type CheckDepositInboundFundsHoldStatus string

const (
	CheckDepositInboundFundsHoldStatusHeld     CheckDepositInboundFundsHoldStatus = "held"
	CheckDepositInboundFundsHoldStatusComplete CheckDepositInboundFundsHoldStatus = "complete"
)

// IsKnown reports whether CheckDepositInboundFundsHoldStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositInboundFundsHoldStatus) IsKnown() bool {
	switch r {
	case CheckDepositInboundFundsHoldStatusHeld, CheckDepositInboundFundsHoldStatusComplete:
		return true
	}
	return false
}

// CheckDepositInboundFundsHoldType A constant representing the object's type.
// For this resource it will always be
// `inbound_funds_hold`.
type CheckDepositInboundFundsHoldType string

const (
	CheckDepositInboundFundsHoldTypeInboundFundsHold CheckDepositInboundFundsHoldType = "inbound_funds_hold"
)

// IsKnown reports whether CheckDepositInboundFundsHoldType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositInboundFundsHoldType) IsKnown() bool {
	return r == CheckDepositInboundFundsHoldTypeInboundFundsHold
}

// CheckDepositStatus the status of the Check Deposit.
type CheckDepositStatus string

const (
	CheckDepositStatusPending   CheckDepositStatus = "pending"
	CheckDepositStatusSubmitted CheckDepositStatus = "submitted"
	CheckDepositStatusRejected  CheckDepositStatus = "rejected"
	CheckDepositStatusReturned  CheckDepositStatus = "returned"
)

// IsKnown reports whether CheckDepositStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositStatus) IsKnown() bool {
	switch r {
	case CheckDepositStatusPending, CheckDepositStatusSubmitted, CheckDepositStatusRejected, CheckDepositStatusReturned:
		return true
	}
	return false
}

// CheckDepositType A constant representing the object's type. For this
// resource it will always be
// `check_deposit`.
type CheckDepositType string

const (
	CheckDepositTypeCheckDeposit CheckDepositType = "check_deposit"
)

// IsKnown reports whether CheckDepositType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckDepositType) IsKnown() bool {
	return r == CheckDepositTypeCheckDeposit
}
